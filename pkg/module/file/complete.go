package file

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"hash"
	"io"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/storage"
	"gorm.io/gorm"
)

// partStream opens only one object at a time and verifies its length and hash
// before moving to the next part. The final writer also hashes the whole file.
type partStream struct {
	rc        context.Context
	driver    storage.Driver
	task      *UploadTask
	index     int64
	current   io.ReadCloser
	remaining int64
	digest    hash.Hash
}

func (s *partStream) Close() error {
	if s.current == nil {
		return nil
	}
	err := s.current.Close()
	s.current = nil
	return err
}

func (s *partStream) Read(buf []byte) (int, error) {
	for {
		if err := s.rc.Err(); err != nil {
			return 0, err
		}
		if s.current == nil {
			if s.index >= s.task.PartCount {
				return 0, io.EOF
			}
			s.index++
			part, ok := s.task.Parts[s.index]
			if !ok {
				return 0, ErrMissingParts
			}
			r, err := s.driver.Open(s.rc, part.Key)
			if err != nil {
				return 0, err
			}
			s.current = r
			s.digest = sha256.New()
			s.remaining = s.task.partLength(s.index)
		}
		n, err := s.current.Read(buf)
		s.remaining -= int64(n)
		if s.remaining < 0 {
			return 0, storage.ErrSizeMismatch
		}
		s.digest.Write(buf[:n])
		if err != io.EOF {
			return n, err
		}
		if err = s.Close(); err != nil {
			return 0, err
		}
		if s.remaining != 0 {
			return 0, storage.ErrSizeMismatch
		}
		if hex.EncodeToString(s.digest.Sum(nil)) != s.task.Parts[s.index].Digest {
			return 0, ErrDigestMismatch
		}
		if n > 0 {
			return n, nil
		}
	}
}

// CompleteUpload requires renewed authorization for the business target.
// Locking the task also excludes expiry and other completions during assembly.
func CompleteUpload(c *ctx.Context, target, id string) (string, error) {
	return CompleteUploadBound(c, target, id, nil)
}

func CompleteUploadBound(c *ctx.Context, target, id string, bind Binding) (string, error) {
	cfg, err := config(c)
	if err != nil {
		return "", err
	}
	rc := requestContext(c)
	db := c.GetAppGorm()
	var (
		result        string
		driver        storage.Driver
		candidate     *File
		keepCandidate bool
		invalidDigest bool
	)
	err = db.WithContext(rc).Transaction(func(tx *gorm.DB) error {
		task, e := findTask(tx, c, target, id, true)
		if e != nil {
			return e
		}
		if task.FileID != "" {
			result = task.FileID
			return nil
		}
		if int64(len(task.Parts)) != task.PartCount {
			return ErrMissingParts
		}
		if e = cfg.validateSize(task.Size); e != nil {
			return e
		}
		_, driver, e = resolve(db, task.StorageCode)
		if e != nil {
			return e
		}
		stream := &partStream{rc: rc, driver: driver, task: &task}
		defer stream.Close()
		candidate, e = writeObject(c, cfg, task.StorageCode, driver, task.Name, task.Size, task.SHA256, stream)
		if errors.Is(e, ErrDigestMismatch) {
			// Immutable parts cannot fix a bad digest. Expire under the assembly lock.
			invalidDigest = true
			return tx.Model(&task).UpdateColumn("expires_at", time.Now().UnixMilli()).Error
		}
		if e != nil {
			return e
		}
		var inserted bool
		result, inserted, e = insertObject(tx, c, candidate, task.Name, bind)
		if e != nil {
			return e
		}
		now := time.Now().UnixMilli()
		if e = tx.Model(&task).Updates(map[string]any{"file_id": result, "updated_at": now, "expires_at": now + 1000*task.TTLSeconds}).Error; e != nil {
			return e
		}
		keepCandidate = inserted
		return nil
	})
	if candidate != nil && !keepCandidate {
		err = discard(rc, driver, candidate.StoragePath, err)
	}
	if err != nil {
		if keepCandidate {
			return "", errors.Join(ErrCommitUncertain, err)
		}
		return "", err
	}
	// Only a committed result allows removal. Failed cleanup remains retryable
	// from the persisted manifest, without changing the result of this upload.
	timeout, cancel := context.WithTimeout(context.WithoutCancel(rc), 10*time.Second)
	defer cancel()
	cleanupErr := cleanupTask(timeout, db, id)
	if invalidDigest {
		return "", errors.Join(ErrDigestMismatch, cleanupErr)
	}
	return result, nil
}
