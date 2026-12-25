package file

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"time"

	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/logger"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/service"
	"github.com/davycun/eta/pkg/module/app"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func cleanupTask(rc context.Context, db *gorm.DB, id string) error {
	return db.WithContext(rc).Transaction(func(tx *gorm.DB) error {
		var task UploadTask
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", id).Take(&task).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		expired := task.ExpiresAt <= time.Now().UnixMilli()
		if !expired && task.FileID == "" {
			return nil
		}
		if len(task.Parts)+len(task.Pending) > 0 {
			if task.StorageCode == "" {
				return ErrInvalidUpload
			}
			_, driver, e := resolve(db, task.StorageCode)
			if e != nil {
				return e
			}
			keys := make([]string, 0, len(task.Parts)+len(task.Pending))
			for _, part := range task.Parts {
				keys = append(keys, part.Key)
			}
			for key := range task.Pending {
				keys = append(keys, key)
			}
			for _, key := range keys {
				if !strings.HasPrefix(key, "eta-part/") || strings.ContainsAny(strings.TrimPrefix(key, "eta-part/"), "/\\") {
					return ErrInvalidUpload
				}
				if e = driver.Delete(rc, key); e != nil && !errors.Is(e, fs.ErrNotExist) {
					return e
				}
			}
		}
		if expired {
			return tx.Delete(&task, "id = ?", task.ID).Error
		}
		if len(task.Parts)+len(task.Pending) == 0 {
			return nil
		}
		return tx.Model(&task).UpdateColumns(map[string]any{"parts": nil, "pending": nil}).Error
	})
}

// CleanupUploads rechecks every selected task under a row lock. It never
// deletes physical files, including for expired completed tasks.
func CleanupUploads(rc context.Context, db *gorm.DB, limit int) error {
	if db == nil || dorm.GetAppId(db) == "" || limit <= 0 {
		return ErrInvalidUpload
	}
	var ids []string
	err := db.WithContext(rc).Model(&UploadTask{}).Where("expires_at <= ? OR (file_id <> '' AND parts IS NOT NULL)", time.Now().UnixMilli()).Order("expires_at").Limit(limit).Pluck("id", &ids).Error
	if err != nil {
		return err
	}
	var failures []error
	for _, id := range ids {
		if err = rc.Err(); err != nil {
			return err
		}
		if err = cleanupTask(rc, db, id); err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}

// RunUploadCleanup runs only during the HTTP server lifetime.
func RunUploadCleanup(rc context.Context) {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-rc.Done():
			return
		case <-ticker.C:
			apps, err := app.LoadAllApp()
			if err != nil {
				logger.Errorf("file cleanup: cannot load apps")
				continue
			}
			for _, ap := range apps {
				if rc.Err() != nil {
					return
				}
				db, e := global.LoadGormSetAppId(ap.ID, ap.GetDatabase())
				if e == nil && db != nil && db.Migrator().HasTable(&UploadTask{}) {
					e = CleanupUploads(rc, db, 100)
				}
				if db != nil && db.Migrator().HasTable(&entity.ExportArtifact{}) {
					e = errors.Join(e, service.CleanupExports(rc, db, 100))
				}
				if e != nil {
					logger.Errorf("file cleanup failed for app %s", ap.ID)
				}
			}
		}
	}
}
