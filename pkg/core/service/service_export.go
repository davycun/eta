package service

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/setting"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const MsgKey = constants.WsKeyDataExport
const ExportTaskName = "XLSX 导出"

// ExportLimits applies to new jobs. Configure it during server initialization.
type ExportLimits struct {
	BatchSize, Workers, Tasks, Rows, Columns int
	Bytes                                    int64
	Retention                                time.Duration
}

var limits = ExportLimits{
	BatchSize: 1000, Workers: 2, Tasks: 2, Rows: 100000, Columns: 256,
	Bytes: 100 << 20, Retention: 24 * time.Hour,
}
var activeExports atomic.Int64
var ErrExportBusy = errors.New("导出任务繁忙，请稍后重试")

func ConfigureExport(l ExportLimits) error {
	if l.BatchSize < 1 || l.BatchSize > 10000 || l.Workers < 1 || l.Tasks < 1 || l.Rows < 1 || l.Rows > 1048575 || l.Columns < 1 || l.Columns > 16384 || l.Bytes < 1 || l.Retention < time.Second {
		return errExport
	}
	limits = l
	return nil
}

func acquireExport() bool {
	if activeExports.Add(1) > int64(limits.Tasks) {
		activeExports.Add(-1)
		return false
	}
	return true
}

func exportStorage(db *gorm.DB, code string) (string, storage.Driver, error) {
	cfg, ok := setting.GetStorageConfig(db)
	if !ok {
		return "", nil, storage.ErrInvalidConfig
	}
	return cfg.ResolveStorage(code)
}

type exportJob struct {
	db       *gorm.DB
	driver   storage.Driver
	req      ExportRequest
	task     entity.DataTask
	artifact entity.ExportArtifact
}

func (s *DefaultService) Export(param *dto.Param, rs *dto.Result) error {
	if param == nil || rs == nil {
		return errExport
	}
	q, ok := param.Data.(ExportRequest)
	c := s.GetContext()
	if !ok || q.NewQuery == nil || c == nil || c.GetAppGorm() == nil || c.GetContextAppId() == "" || c.GetContextUserId() == "" || q.prepare(s.GetEntityConfig(), limits.Columns) != nil {
		return errs.NewClientError("请检查导出目标、字段、筛选和排序条件")
	}
	if !acquireExport() {
		return errs.NewClientError(ErrExportBusy.Error())
	}
	started := false
	defer func() {
		if !started {
			activeExports.Add(-1)
		}
	}()
	db := dorm.WithContext(c.GetAppGorm(), c).Session(&gorm.Session{})
	code, driver, err := exportStorage(db, "")
	if err != nil {
		return errs.NewClientError("导出存储不可用")
	}
	raw, err := json.Marshal(q.ExportInput)
	if err != nil {
		return errExport
	}
	j := exportJob{
		db: db, driver: driver, req: q,
		task: entity.DataTask{Name: ExportTaskName, Tbl: s.GetTableName(), Status: entity.DataTaskProcessing},
		artifact: entity.ExportArtifact{
			Owner: c.GetContextUserId(), App: c.GetContextAppId(), Route: q.Route, Code: q.Code,
			Target: s.GetTableName(), RequestJSON: string(raw), StorageCode: code,
			ObjectKey: "eta-export/" + rand.Text() + ".xlsx", ExpiresAt: time.Now().Add(time.Hour).UnixMilli(),
		},
	}
	err = db.Transaction(func(tx *gorm.DB) error {
		if e := tx.Create(&j.task).Error; e != nil {
			return e
		}
		j.artifact.ID = j.task.ID
		return tx.Create(&j.artifact).Error
	})
	if err != nil {
		return errors.New("创建导出任务失败")
	}
	rs.Data = j.task
	started = true
	go j.run()
	return nil
}

func (j *exportJob) save(tx *gorm.DB) error {
	t := &j.task
	result := tx.Model(&entity.DataTask{}).Where("id = ? AND creator_id = ? AND name = ?", t.ID, j.artifact.Owner, ExportTaskName).Select("Status", "Total", "ProcessedCount", "FailReason").Updates(t)
	if result.Error != nil || result.RowsAffected != 1 {
		return errExport
	}
	return nil
}

func (j *exportJob) run() {
	defer activeExports.Add(-1)
	done := false
	defer func() {
		if recover() != nil || !done {
			j.task.Status = entity.DataTaskFailed
			j.task.FailReason = &ctype.Json{Valid: true, Data: map[string]string{"reason": "导出失败，请检查数据、限额或存储"}}
			j.db.Model(&entity.ExportArtifact{}).Where("id = ? AND digest = ''", j.task.ID).Update("expires_at", time.Now().UnixMilli())
			_ = j.driver.Delete(context.Background(), j.artifact.ObjectKey)
			_ = j.save(j.db)
		}
	}()
	count, err := j.req.query(0, limits.BatchSize)
	if err != nil || count.Total < 0 || count.Total > int64(limits.Rows) {
		return
	}
	j.task.Total = count.Total
	if j.save(j.db) != nil {
		return
	}
	dir, err := os.MkdirTemp("", "eta-export-")
	if err != nil {
		return
	}
	defer os.RemoveAll(dir)
	batch := exportBatch{int(count.Total), limits.BatchSize, limits.Workers, limits.Bytes, j.req.rows}
	digest, err := batch.run(dir, func(n int) error {
		j.task.ProcessedCount = int64(n)
		return j.save(j.db)
	})
	if err != nil {
		return
	}
	j.task.Status = entity.DataTaskMerging
	if j.save(j.db) != nil || mergeBooks(dir, j.req.Fields, batch.total, batch.size) != nil {
		return
	}
	path := filepath.Join(dir, "result.xlsx")
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || info.Size() > limits.Bytes {
		return
	}
	rc, cancel := context.WithDeadline(context.Background(), time.UnixMilli(j.artifact.ExpiresAt))
	defer cancel()
	if j.driver.Put(rc, j.artifact.ObjectKey, f, info.Size()) != nil {
		return
	}
	stat, err := j.driver.Stat(rc, j.artifact.ObjectKey)
	if err != nil || stat.Size != info.Size() {
		return
	}
	check, err := j.driver.Open(rc, j.artifact.ObjectKey)
	if err != nil {
		return
	}
	if check.Close() != nil {
		return
	}
	j.task.Status = entity.DataTaskFinished
	done = j.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&entity.ExportArtifact{}).Where("id = ? AND expires_at > ?", j.task.ID, time.Now().UnixMilli()).Updates(map[string]any{"size": info.Size(), "digest": digest, "expires_at": time.Now().Add(limits.Retention).UnixMilli()})
		if result.Error != nil || result.RowsAffected != 1 {
			return errExport
		}
		return j.save(tx)
	}) == nil
}

// OpenExport replays the public query under the current principal. A change
// to row visibility, order or exported values invalidates the old download.
func OpenExport(rc context.Context, srv iface.Service, a entity.ExportArtifact, t entity.DataTask, q ExportRequest) (io.ReadCloser, error) {
	c := srv.GetContext()
	if a.Digest == "" || a.ID != t.ID || a.Owner != c.GetContextUserId() || a.App != c.GetContextAppId() || a.Target != srv.GetTableName() || a.ExpiresAt <= time.Now().UnixMilli() || t.Status != entity.DataTaskFinished || q.prepare(srv.GetEntityConfig(), limits.Columns) != nil {
		return nil, errExport
	}
	if !acquireExport() {
		return nil, ErrExportBusy
	}
	defer activeExports.Add(-1)
	count, err := q.query(0, limits.BatchSize)
	if err != nil || count.Total != t.Total || count.Total < 0 || count.Total > int64(limits.Rows) {
		return nil, errExport
	}
	batch := exportBatch{int(count.Total), limits.BatchSize, limits.Workers, limits.Bytes, q.rows}
	digest, err := batch.run("", nil)
	if err != nil || digest != a.Digest || a.ExpiresAt <= time.Now().UnixMilli() {
		return nil, errExport
	}
	_, driver, err := exportStorage(c.GetAppGorm(), a.StorageCode)
	if err != nil {
		return nil, err
	}
	return driver.Open(rc, a.ObjectKey)
}

func CleanupExports(rc context.Context, db *gorm.DB, limit int) error {
	if db == nil || limit <= 0 || dorm.GetAppId(db) == "" {
		return errExport
	}
	db = db.WithContext(rc)
	now := time.Now().UnixMilli()
	var ids []string
	if err := db.Model(&entity.ExportArtifact{}).Where("expires_at <= ?", now).Order("expires_at").Limit(limit).Pluck("id", &ids).Error; err != nil {
		return err
	}
	var failures []error
	for _, id := range ids {
		err := db.Transaction(func(tx *gorm.DB) error {
			var a entity.ExportArtifact
			err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ? AND expires_at <= ?", id, now).Take(&a).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			if err != nil || a.App != dorm.GetAppId(db) || !strings.HasPrefix(a.ObjectKey, "eta-export/") {
				return errExport
			}
			if a.Digest == "" {
				if err = tx.Model(&entity.DataTask{}).Where("id = ? AND name = ?", id, ExportTaskName).Update("status", entity.DataTaskFailed).Error; err != nil {
					return err
				}
			}
			_, driver, err := exportStorage(db, a.StorageCode)
			if err != nil {
				return err
			}
			if err = driver.Delete(rc, a.ObjectKey); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
			return tx.Delete(&a).Error
		})
		if err != nil {
			failures = append(failures, err)
		}
	}
	return errors.Join(failures...)
}
