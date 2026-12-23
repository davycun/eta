package service

import (
	"github.com/davycun/eta/pkg/common/caller"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/service/hook"
)

func (s *DefaultService) Create(args *dto.Param, result *dto.Result) error {
	var (
		err error
		cfg = hook.NewSrvConfig(iface.CurdModify, iface.MethodCreate, s.SrvOptions, args, result)
	)
	defer func() {
		_ = cfg.CommitOrRollback(err)
	}()

	cfg.CurDB = dorm.TableWithContext(cfg.TxDB, s.GetContext(), s.GetTableName())
	//支持CreateOrUpdate
	if len(args.Conflict.Columns) > 0 || args.Conflict.OnConstraint != "" {
		cfg.CurDB = cfg.CurDB.Clauses(dto.ConvertConflict(args.Conflict))
	}

	err = caller.NewCaller().
		Call(func(cl *caller.Caller) error {
			return cfg.Before()
		}).
		Call(func(cl *caller.Caller) error {
			cfg.CurDB = cfg.CurDB.Create(args.Data)
			if cfg.CurDB.Error != nil {
				// 仅标记本次导入的目标 INSERT，排除权限、嵌套服务和 After Hook 错误。
				if target, ok := cfg.OriginDB.Get(importTargetKey); ok && target == args && isImportDataError(cfg.CurDB.Error) {
					return &importDataError{cfg.CurDB.Error}
				}
			}
			return cfg.CurDB.Error
		}).
		Call(func(cl *caller.Caller) error {
			result.RowsAffected = cfg.CurDB.RowsAffected
			return cfg.After()
		}).Err
	return err
}
