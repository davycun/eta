package file

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"slices"
	"strings"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrUploadExpired  = errors.New("file: upload expired")
	ErrPartConflict   = errors.New("file: conflicting part")
	ErrMissingParts   = errors.New("file: missing parts")
	ErrDigestMismatch = errors.New("file: digest mismatch")
	ErrInvalidUpload  = errors.New("file: invalid upload")
)

// Target is a stable, server-derived business scope, e.g. drive:<folder ID>.
type UploadRequest struct {
	Target           string
	Name             string
	Size             int64
	SHA256           string
	AuthorizedFileID string // optional, from a record already authorized for reuse
}

type UploadPlan struct {
	Mode            string  `json:"mode"`
	TaskID          string  `json:"task_id,omitempty"`
	FileID          string  `json:"file_id,omitempty"`
	Name            string  `json:"name"`
	Size            int64   `json:"size"`
	SHA256          string  `json:"sha256"`
	PartSize        int64   `json:"part_size,omitempty"`
	PartCount       int64   `json:"part_count,omitempty"`
	PartConcurrency int     `json:"part_concurrency,omitempty"`
	Received        []int64 `json:"received,omitempty"`
	ExpiresAt       int64   `json:"expires_at,omitempty"`
}

func (cfg Config) threshold() int64 {
	if cfg.UploadThreshold == 0 {
		return 50 << 20
	}
	return cfg.UploadThreshold
}

func (t *UploadTask) plan() UploadPlan {
	p := UploadPlan{Mode: "multipart", TaskID: t.ID, FileID: t.FileID, Name: t.Name, Size: t.Size, SHA256: t.SHA256, PartSize: t.PartSize, PartCount: t.PartCount, PartConcurrency: t.PartConcurrency, ExpiresAt: t.ExpiresAt}
	if t.FileID != "" {
		p.Mode = "completed"
		return p
	}
	for n := range t.Parts {
		p.Received = append(p.Received, n)
	}
	slices.Sort(p.Received)
	return p
}

// InitUpload must be called after checking write access to the target.
func InitUpload(c *ctx.Context, req UploadRequest) (UploadPlan, error) {
	return InitUploadBound(c, req, nil)
}

func InitUploadBound(c *ctx.Context, req UploadRequest, bind Binding) (UploadPlan, error) {
	cfg, err := config(c)
	if err != nil {
		return UploadPlan{}, err
	}
	if err = cfg.validateSize(req.Size); err != nil {
		return UploadPlan{}, err
	}
	if req.Target == "" || req.Name == "" || len(req.SHA256) != 64 || req.Size == 1<<63-1 || cfg.threshold() < 0 {
		return UploadPlan{}, ErrInvalidUpload
	}
	if _, err = hex.DecodeString(req.SHA256); err != nil {
		return UploadPlan{}, ErrInvalidUpload
	}
	p := UploadPlan{Mode: "ordinary", Name: req.Name, Size: req.Size, SHA256: strings.ToLower(req.SHA256)}
	// Never use a client-supplied ID for direct uploads. Only a prior
	// successful upload by this user authorizes a digest-only hit.
	if req.Target == directTarget {
		db := c.GetAppGorm().WithContext(requestContext(c))
		var known File
		err = db.Select("id").Where("sha256 = ? AND size = ? AND id IN (?)", p.SHA256, p.Size, uploadedIDs(db, c)).Take(&known).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return UploadPlan{}, err
		}
		req.AuthorizedFileID = known.ID
	}
	if req.AuthorizedFileID != "" {
		id, e := tryReuse(c, req.AuthorizedFileID, p.SHA256, p.Size, p.Name, bind)
		if e != nil {
			return UploadPlan{}, e
		}
		if id != "" {
			p.Mode = "reused"
			p.FileID = id
			return p, nil
		}
	}
	if req.Size <= cfg.threshold() {
		return p, nil
	}
	if cfg.PartSize == 0 {
		cfg.PartSize = 5 << 20
	}
	if cfg.PartConcurrency == 0 {
		cfg.PartConcurrency = 3
	}
	if cfg.UploadTTLSeconds == 0 {
		cfg.UploadTTLSeconds = 86400
	}
	if cfg.PartSize < 1 || cfg.PartConcurrency < 1 || cfg.UploadTTLSeconds < 1 || cfg.UploadTTLSeconds > int64((1<<63-1)/time.Second) {
		return UploadPlan{}, ErrInvalidUpload
	}
	db := c.GetAppGorm()
	code, _, err := resolve(db, "")
	if err != nil {
		return UploadPlan{}, err
	}
	task := UploadTask{Target: req.Target, Name: p.Name, Size: p.Size, SHA256: p.SHA256, StorageCode: code, PartSize: cfg.PartSize, PartCount: 1 + (p.Size-1)/cfg.PartSize, PartConcurrency: cfg.PartConcurrency, TTLSeconds: cfg.UploadTTLSeconds, ExpiresAt: time.Now().UnixMilli() + 1000*cfg.UploadTTLSeconds}
	if err = dorm.WithContext(db.WithContext(requestContext(c)), c).Create(&task).Error; err != nil {
		return UploadPlan{}, err
	}
	return task.plan(), nil
}

func findTask(db *gorm.DB, c *ctx.Context, target, id string, lock bool) (UploadTask, error) {
	var t UploadTask
	if target == "" || id == "" {
		return t, ErrInvalidUpload
	}
	if lock {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := db.Where("id = ? AND creator_id = ? AND target = ?", id, c.GetContextUserId(), target).Take(&t).Error
	if err != nil {
		return t, err
	}
	if t.ExpiresAt <= time.Now().UnixMilli() {
		return t, ErrUploadExpired
	}
	if t.PartSize <= 0 || t.Size <= 0 || t.PartCount != 1+(t.Size-1)/t.PartSize || t.StorageCode == "" {
		return t, ErrInvalidUpload
	}
	return t, nil
}

func UploadProgress(c *ctx.Context, target, id string) (UploadPlan, error) {
	if _, err := config(c); err != nil {
		return UploadPlan{}, err
	}
	t, err := findTask(c.GetAppGorm().WithContext(requestContext(c)), c, target, id, false)
	if err != nil {
		return UploadPlan{}, err
	}
	return t.plan(), nil
}

func (t *UploadTask) partLength(n int64) int64 {
	if n == t.PartCount {
		return t.Size - (n-1)*t.PartSize
	}
	return t.PartSize
}

// UploadPart accepts 1-based indexes. Only metadata updates serialize on the row.
func UploadPart(c *ctx.Context, target, id string, n int64, src io.Reader) error {
	cfg, err := config(c)
	if err != nil {
		return err
	}
	rc := requestContext(c)
	db := c.GetAppGorm().WithContext(rc)
	if n < 1 || src == nil {
		return ErrInvalidUpload
	}
	// Record the random key before writing. A process exit between Put and
	// confirmation then leaves a reclaimable object, not a lost one.
	key := "eta-part/" + rand.Text()
	var t UploadTask
	err = db.Transaction(func(tx *gorm.DB) error {
		var e error
		t, e = findTask(tx, c, target, id, true)
		if e != nil {
			return e
		}
		if n > t.PartCount || t.FileID != "" {
			return ErrInvalidUpload
		}
		if e = cfg.validateSize(t.Size); e != nil {
			return e
		}
		if t.Pending == nil {
			t.Pending = make(map[string]bool)
		}
		t.Pending[key] = true
		return tx.Model(&t).Select("pending").Updates(&t).Error
	})
	if err != nil {
		return err
	}
	_, d, err := resolve(c.GetAppGorm(), t.StorageCode)
	if err != nil {
		return err
	}
	// Failed attempts retain a reservation until deletion is confirmed.
	release := func(cause error) error {
		timeout, cancel := context.WithTimeout(context.WithoutCancel(rc), 10*time.Second)
		defer cancel()
		if e := d.Delete(timeout, key); e != nil && !errors.Is(e, fs.ErrNotExist) {
			return errors.Join(cause, e)
		}
		e := db.WithContext(timeout).Transaction(func(tx *gorm.DB) error {
			current, e := findTask(tx, c, target, id, true)
			if errors.Is(e, gorm.ErrRecordNotFound) || errors.Is(e, ErrUploadExpired) {
				return nil
			}
			if e != nil {
				return e
			}
			if !current.Pending[key] {
				return nil
			}
			delete(current.Pending, key)
			return tx.Model(&current).Select("pending").Updates(&current).Error
		})
		return errors.Join(cause, e)
	}
	h := sha256.New()
	size := t.partLength(n)
	if err = d.Put(rc, key, io.TeeReader(io.LimitReader(src, size+1), h), size); err != nil {
		return release(err)
	}
	part := UploadPartInfo{Key: key, Digest: hex.EncodeToString(h.Sum(nil))}
	keep := false
	err = db.Transaction(func(tx *gorm.DB) error {
		current, e := findTask(tx, c, target, id, true)
		if e != nil {
			return e
		}
		if current.FileID != "" {
			return ErrInvalidUpload
		}
		if old, ok := current.Parts[n]; ok {
			if old.Digest != part.Digest {
				return ErrPartConflict
			}
			return nil
		}
		if current.Parts == nil {
			current.Parts = make(map[int64]UploadPartInfo)
		}
		delete(current.Pending, key)
		current.Parts[n] = part
		now := time.Now().UnixMilli()
		current.ExpiresAt = now + 1000*current.TTLSeconds
		current.UpdatedAt = now
		if e = tx.Model(&current).Select("parts", "pending", "updated_at", "expires_at").Updates(&current).Error; e != nil {
			return e
		}
		keep = true
		return nil
	})
	if !keep {
		return release(err)
	}
	if err != nil {
		return errors.Join(ErrCommitUncertain, err)
	}
	return nil
}
