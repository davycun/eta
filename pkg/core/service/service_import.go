package service

import (
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/common/logger"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/eta/constants"
)

// RegisterImportSource 在模块初始化时注入带上传权限校验的文件读取器。
func RegisterImportSource(open func(*ctx.Context, string) (io.ReadCloser, error)) {
	openImportFile = open
}

var openImportFile func(*ctx.Context, string) (io.ReadCloser, error)
var importSlots = make(chan struct{}, 4)

type ImportRequest struct {
	FileID    string
	BatchSize *int
	Validate  func(*dto.Param) error
	Creator   iface.Service
}

func (s *DefaultService) Import(args *dto.Param, result *dto.Result) error {
	req, ok := args.Data.(ImportRequest)
	if !ok || strings.TrimSpace(req.FileID) == "" || req.Validate == nil || req.Creator == nil {
		return errs.NewClientError("导入参数不完整")
	}
	c, ec := s.GetContext(), s.GetEntityConfig()
	if c.GetContextUserId() == "" || c.GetContextAppId() == "" || c.GetAppGorm() == nil || ec.DisableApi || ec.LocatedAll() || s.GetTableName() == constants.TableDataTask ||
		slices.Contains(ec.DisableMethod, iface.MethodCreate) || len(ec.EnableMethod) > 0 && !slices.Contains(ec.EnableMethod, iface.MethodCreate) {
		return errs.NewClientError("当前实体不允许导入")
	}
	batchSize, err := importBatchSize(req.BatchSize, ec.ImportBatchSize, ec.GetEntityType())
	if err != nil {
		return err
	}
	if openImportFile == nil {
		return errors.New("未注册导入文件来源")
	}
	select {
	case importSlots <- struct{}{}:
	default:
		return errs.NewClientError("导入任务繁忙，请稍后重试")
	}
	started := false
	defer func() {
		if !started {
			<-importSlots
		}
	}()
	src, err := openImportFile(c, req.FileID)
	if err != nil {
		return errs.NewClientError("文件不可用或无权导入")
	}
	defer src.Close()
	sheet, err := readImportSheet(src, ec.GetEntityType())
	if err != nil {
		return errs.NewClientError(err.Error())
	}
	task := entity.DataTask{Tbl: s.GetTableName(), Name: "XLSX 导入", Status: entity.DataTaskProcessing, Total: sheet.total}
	if err = dorm.WithContext(c.GetAppGorm(), c).Create(&task).Error; err != nil {
		sheet.book.Close()
		return errors.New("创建导入任务失败")
	}
	result.Data = task
	started = true
	go s.runImport(req, sheet, task, batchSize)
	return nil
}

type importFailure struct {
	Row    int    `json:"row"`
	Reason string `json:"reason"`
}

func (s *DefaultService) runImport(req ImportRequest, sheet importSheet, task entity.DataTask, batchSize int) {
	defer func() { <-importSlots }()
	c := s.GetContext()
	defer sheet.book.Close()
	progress := importProgress{task: &task}
	var completed bool
	save := func() bool {
		if len(progress.failures) > 0 {
			task.FailReason = &ctype.Json{Valid: true, Data: progress.failures}
		}
		tx := dorm.WithContext(c.GetAppGorm(), c).Model(&entity.DataTask{}).Where("id = ? AND creator_id = ?", task.ID, c.GetContextUserId()).Select("Status", "ProcessedCount", "FailCount", "FailReason").Updates(&task)
		return tx.Error == nil && tx.RowsAffected == 1
	}
	defer func() {
		if recover() != nil || !completed || task.ProcessedCount != task.Total {
			task.Status = entity.DataTaskFailed
		} else {
			task.Status = entity.DataTaskFinished
		}
		if !save() {
			logger.Errorf("无法更新导入任务 %s", task.ID)
		}
	}()
	batch := make([]importRow, 0, batchSize)
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		if err := s.createImportBatch(req, sheet, batch, &progress); err != nil {
			return err
		}
		clear(batch)
		batch = batch[:0]
		if task.ProcessedCount < task.Total && !save() {
			return errors.New("保存进度失败")
		}
		return nil
	}
	err := sheet.scan(func(row importRow) error {
		if row.number == 1 {
			return nil
		}
		batch = append(batch, row)
		if len(batch) == batchSize {
			return flush()
		}
		return nil
	})
	if err == nil {
		err = flush()
	}
	completed = err == nil
}
