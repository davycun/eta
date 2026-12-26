package plugin_auth

import (
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/filter"
	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/service/hook"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/template"
	"gorm.io/gorm"
)

type subject struct{ table, id string }

// Resolve membership against this APP and transaction, including revocations.
func subjects(db *gorm.DB, uid string) (map[subject]bool, error) {
	out := map[subject]bool{{constants.TableUser, uid}: true}
	for edge, target := range map[string]string{constants.TableUser2Role: constants.TableRole, constants.TableUser2Dept: constants.TableDept} {
		var ids []string
		if err := dorm.Table(db, edge).Where("from_id = ?", uid).Pluck("to_id", &ids).Error; err != nil {
			return nil, err
		}
		for _, id := range ids {
			out[subject{target, id}] = true
		}
	}
	return out, nil
}

func operation(m iface.Method) auth.Type {
	switch m {
	case iface.MethodCreate:
		return auth.Create
	case iface.MethodUpdate, iface.MethodUpdateByFilters:
		return auth.Edit
	case iface.MethodDelete, iface.MethodDeleteByFilters:
		return auth.Delete
	}
	return auth.Read
}

func rights(db *gorm.DB, who map[subject]bool) (map[string]auth.Type, error) {
	var ids []string
	for s := range who {
		ids = append(ids, s.id)
	}
	var grants []auth.Auth2Role
	if err := dorm.Table(db, constants.TableAuth2Role).Where("from_table = ? AND auth_table = ? AND to_id IN ?", constants.TableTemplate, constants.TableTemplate, ids).Find(&grants).Error; err != nil {
		return nil, err
	}
	out := map[string]auth.Type{}
	for _, g := range grants {
		if who[subject{g.ToTable, g.ToId}] {
			out[g.FromId] |= g.AuthType
		}
	}
	return out, nil
}

// TemplateAccess applies definition and dynamic row permissions before optional hooks.
func TemplateAccess(cfg *hook.SrvConfig) error {
	tb := cfg.GetTableName()
	t := template.GetContextTemplate(cfg.Ctx)
	definition := tb == constants.TableTemplate || tb == constants.TableTemplateHistory
	// Nested static services (for example the operation log) inherit the request context.
	if !definition && (t.ID == "" || (cfg.EC.Name != "" && tb != t.GetTableName())) {
		return protectGrants(cfg)
	}
	cfg.ResourceScoped = true
	p := cfg.Param
	p.AuthFilters = nil
	p.AuthRecursiveFilters = nil
	p.Auth2RoleFilters = nil
	uid := cfg.Ctx.GetContextUserId()
	op := operation(cfg.Method)
	if op == auth.Edit {
		p.SingleTransaction = true
	}
	if op == auth.Create && (len(p.Conflict.Columns) > 0 || p.Conflict.OnConstraint != "") {
		return errs.NoPermission
	}
	if op == auth.Create || op == auth.Edit {
		for _, v := range cfg.Values {
			f := v.FieldByName(entity.CreatorIdFieldName)
			if f.IsValid() && !f.IsZero() && (op != auth.Create || f.String() != uid) {
				return errs.NoPermission
			}
			if definition && op == auth.Create && !cfg.Ctx.GetContextIsManager() {
				v.FieldByName(entity.IdFieldName).SetString("")
			}
		}
	}
	if definition {
		if uid == "" {
			return errs.NoPermission
		}
		if tb == constants.TableTemplateHistory && op != auth.Read {
			return errs.NoPermission
		}
		if cfg.Ctx.GetContextIsManager() || op == auth.Create {
			return nil
		}
	} else {
		// Cached definitions may outlive disabling or changing a public form.
		var current template.Template
		if err := dorm.Table(cfg.TxDB, constants.TableTemplate).Where("id = ?", t.ID).Take(&current).Error; err != nil {
			return err
		}
		if current.Status != template.Ready || current.GetTableName() != tb || current.Code != t.Code {
			return errs.NoPermission
		}
		if op == auth.Create && template.IsPublicSubmission(cfg.Ctx, current.ID) {
			if current.Type != "public" {
				return errs.NoPermission
			}
			return publicInsert(cfg)
		}
		if uid == "" {
			return errs.NoPermission
		}
		if cfg.Ctx.GetContextIsManager() || uid == current.CreatorId {
			return nil
		}
	}
	who, err := subjects(cfg.TxDB, uid)
	if err != nil {
		return err
	}
	grants, err := rights(cfg.TxDB, who)
	if err != nil {
		return err
	}
	if definition {
		prefix := ""
		if tb == constants.TableTemplateHistory {
			prefix = "h_"
		}
		allowed := []filter.Filter{{Column: prefix + "creator_id", Operator: filter.Eq, Value: uid}}
		var ids []string
		for id, bits := range grants {
			if bits&op == op {
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			allowed = append(allowed, filter.Filter{LogicalOperator: filter.Or, Column: prefix + "id", Operator: filter.IN, Value: ids})
		}
		p.AuthFilters = allowed
	} else {
		if grants[t.ID]&auth.Read == 0 {
			return errs.NoPermission
		}
		if err := dataRules(cfg, who, op); err != nil {
			return err
		}
	}
	if len(p.AuthFilters) == 0 {
		return nil
	}
	switch cfg.Method {
	case iface.MethodCreate:
		cfg.CheckInsert = func() error { return checkIDs(cfg) }
	case iface.MethodUpdate, iface.MethodDelete:
		return checkIDs(cfg)
	}
	return nil
}

// Check all requested IDs before the first write, or before committing INSERT.
func checkIDs(cfg *hook.SrvConfig) error {
	var ids []string
	for _, v := range cfg.Values {
		ids = append(ids, v.FieldByName(entity.IdFieldName).String())
	}
	wh := filter.ResolveWhereTable(cfg.GetTableName(), cfg.Param.AuthFilters, cfg.DbType)
	if wh == "" || len(ids) == 0 {
		return errs.NoPermission
	}
	var n int64
	if err := dorm.Table(cfg.TxDB, cfg.GetTableName()).Where("id IN ?", ids).Where(wh).Count(&n).Error; err != nil {
		return err
	}
	if n != int64(len(ids)) {
		return errs.NoPermission
	}
	return nil
}

func dataRules(cfg *hook.SrvConfig, who map[subject]bool, op auth.Type) error {
	tb := cfg.GetTableName()
	var links []auth.Auth2Role
	if err := dorm.Table(cfg.TxDB, constants.TableAuth2Role).Where("auth_table = ? AND from_table IN ?", tb, []string{constants.TablePermission, tb}).Find(&links).Error; err != nil {
		return err
	}
	var rules, rows []string
	configured := false
	for _, g := range links {
		if g.AuthType&op != op {
			continue
		}
		configured = true
		if !who[subject{g.ToTable, g.ToId}] {
			continue
		}
		if g.FromTable == tb {
			rows = append(rows, g.FromId)
		} else {
			rules = append(rules, g.FromId)
		}
	}
	if !configured {
		return nil
	}
	if len(rules)+len(rows) == 0 {
		return errs.NoPermission
	}
	p := cfg.Param
	if len(rows) > 0 {
		p.AuthFilters = append(p.AuthFilters, filter.Filter{Column: "id", Operator: filter.IN, Value: rows})
	}
	if len(rules) == 0 {
		return nil
	}
	var perms []auth.Permission
	if err := dorm.Table(cfg.TxDB, constants.TablePermission).Where("id IN ?", rules).Find(&perms).Error; err != nil {
		return err
	}
	found := map[string]bool{}
	for _, r := range perms {
		if r.TbName != tb && r.TbName != auth.PermissionForAll {
			return errs.NoPermission
		}
		found[r.ID] = true
		if len(r.RecursiveFilters) > 0 && op != auth.Read {
			return errs.NoPermission
		}
		if len(r.Filters) == 0 && len(r.RecursiveFilters) == 0 {
			return errs.NoPermission
		}
		bindUser(r.Filters, cfg.Ctx.GetContextUserId())
		bindUser(r.RecursiveFilters, cfg.Ctx.GetContextUserId())
		if len(r.Filters) > 0 {
			if filter.ResolveWhereTable(tb, r.Filters, cfg.DbType) == "" {
				return errs.NoPermission
			}
			p.AuthFilters = append(p.AuthFilters, filter.Filter{LogicalOperator: filter.And, Filters: r.Filters})
		}
		p.AuthRecursiveFilters = append(p.AuthRecursiveFilters, r.RecursiveFilters...)
	}
	for _, id := range rules {
		if !found[id] {
			return errs.NoPermission
		}
	}
	return nil
}

func bindUser(fs []filter.Filter, uid string) {
	for i := range fs {
		if fs[i].Value == "$current_user_id" {
			fs[i].Value = uid
		}
		bindUser(fs[i].Filters, uid)
	}
}
