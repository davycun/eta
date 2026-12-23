package service

import (
	"errors"
	"reflect"
	"slices"

	"github.com/davycun/eta/pkg/common/dorm/xa"
	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

const (
	maxImportRows   = 10000
	importTargetKey = "eta:import:target"
)

func importBatchSize(requested *int, configured int, t reflect.Type) (int, error) {
	size := configured
	if size == 0 {
		size = 1000
	}
	if requested != nil {
		size = *requested
	}
	if size < 1 || size > maxImportRows {
		return 0, errs.NewClientError("batch_size 必须在 1 到 10000 之间")
	}
	// 按实体的全部字段保守估算参数数目，预留 Hook 及额外绑定参数空间。
	fields := max(1, len(reflect.VisibleFields(t)))
	return min(size, max(1, 60000/fields)), nil
}

type importProgress struct {
	task     *entity.DataTask
	failures []importFailure
}

func (p *importProgress) fail(row int, reason string) {
	p.failures = append(p.failures, importFailure{row, reason})
	p.task.FailCount++
	p.task.ProcessedCount++
}

type importDataError struct{ error }

func isImportDataError(err error) bool {
	var pg interface{ SQLState() string }
	var my *mysql.MySQLError
	switch {
	case errors.Is(err, gorm.ErrDuplicatedKey), errors.Is(err, gorm.ErrForeignKeyViolated), errors.Is(err, gorm.ErrCheckConstraintViolated):
		return true
	case errors.As(err, &pg):
		switch pg.SQLState() {
		case "23502", "23503", "23505", "23514", "23P01", "22001", "22003", "22P02":
			return true
		}
	case errors.As(err, &my):
		switch my.Number {
		case 1048, 1062, 1264, 1406, 1452, 3819:
			return true
		}
	}
	return false
}

// 每次尝试都从原始行构建独立实体，避免重用 Hook 回填的 ID、密文或密码散列。
func (s *DefaultService) createImportBatch(req ImportRequest, sheet importSheet, rows []importRow, progress *importProgress) error {
	first := len(progress.failures)
	err := writeImportRows(rows, progress, !s.GetEntityConfig().DisableImportRetry, func(rows []importRow) ([]importRow, error) {
		data := s.NewEntitySlicePointer()
		dst := reflect.ValueOf(data).Elem()
		dst.Grow(len(rows))
		valid := make([]importRow, 0, len(rows))
		for _, row := range rows {
			p := &dto.Param{}
			p.Data = s.NewEntitySlicePointer()
			reason := sheet.bind(row.values, p.Data)
			if reason == "" && req.Validate(p) != nil {
				reason = "新增字段校验失败"
			}
			if reason != "" {
				progress.fail(row.number, reason)
				continue
			}
			dst.Set(reflect.AppendSlice(dst, reflect.ValueOf(p.Data).Elem()))
			valid = append(valid, row)
		}
		if len(valid) == 0 {
			return nil, nil
		}
		p := &dto.Param{}
		p.Data = data
		return valid, insertImportBatch(req.Creator, p, len(valid))
	})
	// 校验失败和写入失败的记录按原文件顺序展示。
	slices.SortFunc(progress.failures[first:], func(a, b importFailure) int { return a.Row - b.Row })
	return err
}

func writeImportRows(rows []importRow, progress *importProgress, retry bool, attempt func([]importRow) ([]importRow, error)) error {
	valid, err := attempt(rows)
	if err == nil {
		progress.task.ProcessedCount += int64(len(valid))
		return nil
	}
	if _, ok := err.(*importDataError); !ok || len(valid) == 0 {
		return err
	}
	if len(valid) == 1 {
		progress.fail(valid[0].number, "新增失败，请检查字段值及数据库约束")
		return nil
	}
	if !retry {
		return err
	}
	mid := len(valid) / 2
	if err = writeImportRows(valid[:mid], progress, retry, attempt); err != nil {
		return err
	}
	return writeImportRows(valid[mid:], progress, retry, attempt)
}

func insertImportBatch(creator iface.Service, p *dto.Param, count int) error {
	db := creator.GetDB()
	if xa.InTransaction(db) {
		return errors.New("导入需要独立事务")
	}
	tx := xa.Transaction(db)
	if tx.Error != nil {
		return tx.Error
	}
	tx.Statement.Settings.Store(importTargetKey, p)
	creator.SetDB(tx)
	defer creator.SetDB(db)
	finished := false
	defer func() {
		if !finished {
			xa.CommitOrRollback(tx, errors.New("导入中断"))
		}
	}()
	var result dto.Result
	err := creator.Create(p, &result)
	if err == nil && result.RowsAffected != int64(count) {
		err = errors.New("新增行数不匹配")
	}
	finished = true
	if finishErr := xa.Finish(tx, err); finishErr != nil {
		return errors.New("无法确认导入事务结果")
	}
	return err
}
