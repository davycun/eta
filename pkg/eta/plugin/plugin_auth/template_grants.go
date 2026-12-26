package plugin_auth

import (
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/filter"
	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/service/hook"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/template"
)

// Check both persisted targets and incoming values. A partial update must
// never move an existing grant to a resource controlled by another owner.
func protectGrants(cfg *hook.SrvConfig) error {
	if cfg.CurdType != iface.CurdModify || cfg.Ctx.GetContextIsManager() {
		return nil
	}
	tb := cfg.GetTableName()
	switch tb {
	case constants.TableAuth2Role, constants.TablePermission, constants.TableUser2Role, constants.TableUser2Dept:
	default:
		return nil
	}
	if len(cfg.Param.Conflict.Columns) > 0 || cfg.Param.Conflict.OnConstraint != "" {
		return errs.NoPermission
	}
	db := cfg.TxDB
	var models []template.Template
	if err := dorm.Table(db, constants.TableTemplate).Select("id", "code", "creator_id", "table").Find(&models).Error; err != nil {
		return err
	}
	tables := map[string]string{}
	owners := map[string]bool{}
	uid := cfg.Ctx.GetContextUserId()
	for _, t := range models {
		tables[t.GetTableName()] = t.ID
		owners[t.ID] = uid != "" && uid == t.CreatorId
	}
	who, err := subjects(db, uid)
	if err != nil {
		return err
	}
	bits, err := rights(db, who)
	if err != nil {
		return err
	}
	admin := func(id string) bool { return owners[id] || bits[id]&auth.Admin == auth.Admin }
	target := dorm.Table(db, tb)
	switch cfg.Method {
	case iface.MethodUpdateByFilters, iface.MethodDeleteByFilters:
		wh := filter.ResolveWhereTable(tb, cfg.Param.Filters, cfg.DbType)
		if wh == "" {
			return errs.NoPermission
		}
		target = target.Where(wh)
	default:
		var ids []string
		for _, v := range cfg.Values {
			ids = append(ids, v.FieldByName("ID").String())
		}
		target = target.Where("id IN ?", ids)
	}
	switch tb {
	case constants.TableAuth2Role:
		var grants []auth.Auth2Role
		if cfg.Method != iface.MethodCreate {
			if err := target.Find(&grants).Error; err != nil {
				return err
			}
		}
		protected := false
		for _, g := range grants {
			if g.FromTable == constants.TableTemplate || g.AuthTable == constants.TableTemplate {
				protected = true
				if g.FromTable != constants.TableTemplate || g.AuthTable != constants.TableTemplate || !admin(g.FromId) {
					return errs.NoPermission
				}
			}
			if id := tables[g.AuthTable]; id != "" {
				protected = true
				if !admin(id) {
					return errs.NoPermission
				}
			}
		}
		for _, v := range cfg.Values {
			g, ok := v.Interface().(auth.Auth2Role)
			if !ok {
				return errs.NoPermission
			}
			definition := g.FromTable == constants.TableTemplate || g.AuthTable == constants.TableTemplate
			id := tables[g.AuthTable]
			if operation(cfg.Method) == auth.Edit {
				// Revoke and re-grant to move a grant between resources.
				if definition || id != "" || (protected && (g.FromId != "" || g.FromTable != "" || g.AuthTable != "" || g.ToId != "" || g.ToTable != "")) {
					return errs.NoPermission
				}
				continue
			}
			if definition && (g.FromTable != constants.TableTemplate || g.AuthTable != constants.TableTemplate || !admin(g.FromId)) {
				return errs.NoPermission
			}
			if id != "" && !admin(id) {
				return errs.NoPermission
			}
		}
	case constants.TablePermission:
		var perms []auth.Permission
		if cfg.Method != iface.MethodCreate {
			if err := target.Find(&perms).Error; err != nil {
				return err
			}
		}
		for _, v := range cfg.Values {
			perms = append(perms, v.Interface().(auth.Permission))
		}
		for _, p := range perms {
			if id := tables[p.TbName]; id != "" && !admin(id) {
				return errs.NoPermission
			}
			if p.TbName == auth.PermissionForAll {
				return errs.NoPermission
			}
		}
	default:
		// Membership changes affecting protected roles/departments require APP management.
		var ids []string
		if cfg.Method != iface.MethodCreate {
			if err := target.Pluck("to_id", &ids).Error; err != nil {
				return err
			}
		}
		for _, v := range cfg.Values {
			ids = append(ids, v.FieldByName("ToId").String())
		}
		names := []string{constants.TableTemplate}
		for name := range tables {
			names = append(names, name)
		}
		var n int64
		if err := dorm.Table(db, constants.TableAuth2Role).Where("to_id IN ? AND auth_table IN ?", ids, names).Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return errs.NoPermission
		}
	}
	return nil
}
