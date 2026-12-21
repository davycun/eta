package file

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"mime"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/module/setting"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ErrCommitUncertain means the candidate object was retained for reconciliation.
// Callers can retry the same content through the normal deduplication path.
var ErrCommitUncertain = errors.New("file: could not confirm metadata commit")

type Config struct {
	AccessTokenTTLSeconds int64    `json:"access_token_ttl_seconds"`
	DirectTTLSeconds      int64    `json:"direct_ttl_seconds"`
	PublicBaseURL         string   `json:"public_base_url"`
	UploadThreshold       int64    `json:"upload_threshold_bytes"`
	PartSize              int64    `json:"part_size_bytes"`
	PartConcurrency       int      `json:"part_concurrency"`
	UploadTTLSeconds      int64    `json:"upload_ttl_seconds"`
	MaxSize               int64    `json:"max_size_bytes"`
	AllowedTypes          []string `json:"allowed_mime_types"`
}

const (
	ConfigCategory = "setting_file_category"
	ConfigName     = "setting_file_name"
)

func requestContext(c *ctx.Context) context.Context {
	if g := c.GetGinContext(); g != nil && g.Request != nil {
		return g.Request.Context()
	}
	return context.Background()
}

func config(c *ctx.Context) (Config, error) {
	db := c.GetAppGorm()
	if db == nil || c.GetContextUserId() == "" || c.GetContextAppId() == "" || dorm.GetAppId(db) != c.GetContextAppId() {
		return Config{}, errors.New("file: missing authenticated APP context")
	}
	return setting.GetConfig[Config](db, ConfigCategory, ConfigName)
}

// File objects must be stored in private instances, separate from legacy public paths.
func resolve(db *gorm.DB, code string) (string, storage.Driver, error) {
	cfg, ok := setting.GetStorageConfig(db)
	if !ok || len(cfg.Instances) == 0 {
		return "", nil, storage.ErrInvalidConfig
	}
	return cfg.ResolveStorage(code)
}

func (cfg Config) validateSize(size int64) error {
	if size < 0 || cfg.MaxSize < 0 || cfg.MaxSize > 0 && size > cfg.MaxSize {
		return storage.ErrSizeMismatch
	}
	return nil
}

var ErrTypeDenied = errors.New("file: MIME type denied")

func (cfg Config) validateType(typ string) error {
	if len(cfg.AllowedTypes) > 0 && !slices.Contains(cfg.AllowedTypes, typ) {
		return ErrTypeDenied
	}
	return nil
}

// Binding attaches a business record inside the File metadata transaction.
// Use only tx for database writes. Returning an error aborts the upload.
type Binding func(tx *gorm.DB, fileID string) error

// Upload is called after checking the business target's write permission.
// An empty digest is allowed when the business accepts server-only hashing.
func Upload(c *ctx.Context, name string, size int64, digest string, src io.Reader) (string, error) {
	return UploadBound(c, name, size, digest, src, nil)
}

func UploadBound(c *ctx.Context, name string, size int64, digest string, src io.Reader, bind Binding) (string, error) {
	cfg, err := config(c)
	if err != nil {
		return "", err
	}
	threshold := cfg.threshold()
	if err = cfg.validateSize(size); err != nil {
		return "", err
	}
	if src == nil || size > threshold || size == 1<<63-1 {
		return "", storage.ErrSizeMismatch
	}
	if digest != "" {
		if len(digest) != 64 {
			return "", ErrInvalidUpload
		}
		if _, err = hex.DecodeString(digest); err != nil {
			return "", ErrInvalidUpload
		}
	}
	db := c.GetAppGorm()
	code, driver, err := resolve(db, "")
	if err != nil {
		return "", err
	}
	obj, err := writeObject(c, cfg, code, driver, name, size, digest, src)
	if err != nil {
		return "", err
	}
	rc := requestContext(c)
	// A failed INSERT can be compensated. A lost COMMIT response cannot:
	// a concurrent read may still miss a transaction that is about to commit.
	var inserted bool
	var id string
	err = db.WithContext(rc).Transaction(func(tx *gorm.DB) error {
		var e error
		id, inserted, e = insertObject(tx, c, obj, name, bind)
		return e
	})
	cleanup := func(cause error) error { return discard(rc, driver, obj.StoragePath, cause) }
	if err != nil {
		if !inserted {
			return "", cleanup(err)
		}
		verify, cancel := context.WithTimeout(context.WithoutCancel(rc), 10*time.Second)
		defer cancel()
		var committed File
		check := db.WithContext(verify).Where("id = ? AND storage_code = ? AND storage_path = ?", obj.ID, obj.StorageCode, obj.StoragePath).Take(&committed)
		if check.Error != nil {
			return "", errors.Join(ErrCommitUncertain, err, check.Error)
		}
		return committed.ID, nil
	}
	if inserted {
		return obj.ID, nil
	}
	if err = cleanup(nil); err != nil {
		return "", err
	}
	return id, nil
}

func insertObject(tx *gorm.DB, c *ctx.Context, obj *File, name string, bind Binding) (string, bool, error) {
	insert := dorm.WithContext(tx, c).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "sha256"}, {Name: "size"}}, DoNothing: true}).Create(obj)
	if insert.Error != nil {
		return "", false, insert.Error
	}
	id := obj.ID
	inserted := insert.RowsAffected == 1
	if !inserted {
		var existing File
		if err := tx.Where("sha256 = ? AND size = ?", obj.SHA256, obj.Size).Take(&existing).Error; err != nil {
			return "", false, err
		}
		id = existing.ID
	}
	// A record failure rolls the transaction back, so the candidate can be removed.
	if err := recordUpload(tx, c, id, name, bind); err != nil {
		return "", false, err
	}
	return id, inserted, nil
}

func discard(rc context.Context, driver storage.Driver, key string, cause error) error {
	timeout, cancel := context.WithTimeout(context.WithoutCancel(rc), 10*time.Second)
	defer cancel()
	return errors.Join(cause, driver.Delete(timeout, key))
}

func writeObject(c *ctx.Context, cfg Config, code string, driver storage.Driver, name string, size int64, digest string, src io.Reader) (*File, error) {
	rc := requestContext(c)
	if err := rc.Err(); err != nil {
		return nil, err
	}
	r := bufio.NewReader(io.LimitReader(src, size+1))
	prefix, err := r.Peek(512)
	if err != nil && err != io.EOF {
		return nil, err
	}
	typ, _, _ := mime.ParseMediaType(http.DetectContentType(prefix))
	if err = cfg.validateType(typ); err != nil {
		return nil, err
	}
	obj := &File{StorageCode: code, StoragePath: "eta-file/" + rand.Text(), Size: size, MimeType: typ, Extension: strings.ToLower(path.Ext(name))}
	if err = entity.BeforeCreate(&obj.BaseEntity, c); err != nil {
		return nil, err
	}
	h := sha256.New()
	cleanup := func(cause error) error {
		return discard(rc, driver, obj.StoragePath, cause)
	}
	if err = driver.Put(rc, obj.StoragePath, io.TeeReader(r, h), size); err != nil {
		return nil, err
	}
	obj.SHA256 = hex.EncodeToString(h.Sum(nil))
	if digest != "" && !strings.EqualFold(digest, obj.SHA256) {
		return nil, cleanup(ErrDigestMismatch)
	}
	if err = rc.Err(); err != nil {
		return nil, cleanup(err)
	}
	return obj, nil
}

// TryReuse requires a server-side decision authorizing reuse, not just reading.
// Use InitUpload when the original name is available.
// Missing permission and a digest miss both require a normal upload.
func TryReuse(c *ctx.Context, authorizedID, digest string, size int64) (string, error) {
	return tryReuse(c, authorizedID, digest, size, "", nil)
}

func tryReuse(c *ctx.Context, authorizedID, digest string, size int64, name string, bind Binding) (string, error) {
	cfg, err := config(c)
	if err != nil || authorizedID == "" {
		return "", err
	}
	if err = cfg.validateSize(size); err != nil {
		return "", err
	}
	var obj File
	err = c.GetAppGorm().WithContext(requestContext(c)).Where("id = ? AND sha256 = ? AND size = ?", authorizedID, strings.ToLower(digest), size).Take(&obj).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if err = cfg.validateType(obj.MimeType); err != nil {
		return "", err
	}
	err = c.GetAppGorm().WithContext(requestContext(c)).Transaction(func(tx *gorm.DB) error {
		return recordUpload(tx, c, obj.ID, name, bind)
	})
	if err != nil {
		return "", err
	}
	return obj.ID, nil
}
