package drive

import (
	"errors"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/service"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"gorm.io/gorm"
)

var ErrDenied = errors.New("Drive 资源不存在或无权操作")

func appDB(c *ctx.Context) (*gorm.DB, error) {
	if c == nil || c.GetContextUserId() == "" || c.GetContextAppId() == "" {
		return nil, ErrDenied
	}
	db := c.GetAppGorm()
	if db == nil || dorm.GetAppId(db) != c.GetContextAppId() {
		return nil, ErrDenied
	}
	return db, nil
}

func lookup(db *gorm.DB, id string) (Drive, error) {
	var d Drive
	if id == "" {
		return d, ErrDenied
	}
	err := db.Where("id = ?", id).Take(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = ErrDenied
	}
	return d, err
}

// pathIDs includes the boundary node. Moves must check the whole path even
// when a directory has opted out of permission inheritance.
func pathIDs(db *gorm.DB, d Drive, full bool) ([]string, error) {
	seen := map[string]bool{}
	var ids []string
	for {
		if seen[d.ID] {
			return nil, ErrDenied
		}
		seen[d.ID] = true
		ids = append(ids, d.ID)
		if d.ParentID == "" || (!full && (d.InheritAuth == nil || !*d.InheritAuth)) {
			return ids, nil
		}
		parent, err := lookup(db, d.ParentID)
		if err != nil {
			return nil, err
		}
		if parent.Type != Folder {
			return nil, ErrDenied
		}
		d = parent
	}
}

func check(c *ctx.Context, db *gorm.DB, d Drive, need auth.Type) error {
	if c.GetContextIsManager() {
		return nil
	}
	ids, err := pathIDs(db, d, false)
	if err != nil {
		return err
	}
	var grants []auth.Auth2Role
	err = subjectGrants(c, db).Where("(from_table = ? AND from_id IN ?) OR from_table = ?", constants.TableDrive, ids, constants.TablePermission).Find(&grants).Error
	if err != nil {
		return err
	}
	var bits auth.Type
	scopes := map[string]auth.Type{}
	for _, g := range grants {
		if g.FromTable == constants.TableDrive {
			bits |= g.AuthType
		} else if g.AuthType&need != 0 {
			scopes[g.FromId] |= g.AuthType
		}
	}
	if bits&need != need {
		return ErrDenied
	}
	if len(scopes) == 0 {
		return nil
	}
	return checkScope(db, d.ID, need, scopes)
}

func subjectGrants(c *ctx.Context, db *gorm.DB) *gorm.DB {
	uid := c.GetContextUserId()
	members := func(table string) *gorm.DB { return dorm.Table(db, table).Select("to_id").Where("from_id = ?", uid) }
	return db.Model(&auth.Auth2Role{}).Where("auth_table = ?", constants.TableDrive).
		Where("(to_table = ? AND to_id = ?) OR (to_table = ? AND to_id IN (?)) OR (to_table = ? AND to_id IN (?))",
			constants.TableUser, uid, constants.TableRole, members(constants.TableUser2Role), constants.TableDept, members(constants.TableUser2Dept))
}

// A combined action must satisfy the data scope for each required bit.
func checkScope(db *gorm.DB, id string, need auth.Type, scopes map[string]auth.Type) error {
	q, err := applyScopes(db, db.Model(&Drive{}).Where("id = ?", id), need, scopes)
	if err != nil {
		return err
	}
	var n int64
	if err = q.Count(&n).Error; err != nil {
		return err
	}
	if n != 1 {
		return ErrDenied
	}
	return nil
}

func applyScopes(db, q *gorm.DB, need auth.Type, scopes map[string]auth.Type) (*gorm.DB, error) {
	if len(scopes) == 0 {
		return q, nil
	}
	ec, ok := iface.GetEntityConfigByTableName(constants.TableDrive)
	if !ok {
		return nil, ErrDenied
	}
	ids := make([]string, 0, len(scopes))
	for key := range scopes {
		ids = append(ids, key)
	}
	var perms []auth.Permission
	if err := db.Where("id IN ?", ids).Order("id").Find(&perms).Error; err != nil {
		return nil, err
	}
	if len(perms) != len(ids) {
		return nil, ErrDenied
	}
	for bit := auth.Read; bit <= auth.Usage; bit <<= 1 {
		if need&bit == 0 {
			continue
		}
		p := dto.Param{}
		p.Columns = []string{"id"}
		p.LoadAll = true
		for _, pm := range perms {
			if scopes[pm.ID]&bit == 0 {
				continue
			}
			if pm.TbName != constants.TableDrive && pm.TbName != auth.PermissionForAll {
				return nil, ErrDenied
			}
			p.AuthFilters = append(p.AuthFilters, pm.Filters...)
			p.AuthRecursiveFilters = append(p.AuthRecursiveFilters, pm.RecursiveFilters...)
		}
		if len(p.AuthFilters)+len(p.AuthRecursiveFilters) == 0 {
			continue
		}
		sql, _, err := service.BuildParamSql(db, &p, &ec)
		if err != nil {
			return nil, err
		}
		q = q.Where("id IN (SELECT id FROM (" + sql + ") AS drive_scope)")
	}
	return q, nil
}
