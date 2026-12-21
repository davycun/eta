package drive

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Subject struct {
	Table string
	ID    string
}

// Grant replaces one direct grant. It never changes inherited permissions.
func Grant(c *ctx.Context, id string, to Subject, bits auth.Type) error {
	if bits <= 0 || bits&^auth.Admin != 0 {
		return ErrInvalid
	}
	return changeGrant(c, id, to, bits)
}

// Revoke removes only the direct grant, even if the subject has left the APP.
func Revoke(c *ctx.Context, id string, to Subject) error {
	return changeGrant(c, id, to, 0)
}

func changeGrant(c *ctx.Context, id string, to Subject, bits auth.Type) error {
	db, err := appDB(c)
	if err != nil {
		return err
	}
	if to.ID == "" || (to.Table != constants.TableUser && to.Table != constants.TableRole && to.Table != constants.TableDept) {
		return ErrInvalid
	}
	action := "grant"
	if bits == 0 {
		action = "revoke"
	}
	var targets []string
	detail := fmt.Sprintf("subject=%s/%s bits=%d", to.Table, to.ID, bits)
	err = withAudit(c, db, action, detail, &targets, func(tx *gorm.DB) error {
		d, e := lookup(tx.Clauses(clause.Locking{Strength: "UPDATE"}), id)
		if e != nil {
			return e
		}
		targets = append(targets, d.ID)
		if e = check(c, tx, d, auth.Admin); e != nil {
			return e
		}
		if d.ParentID == "" && strings.HasPrefix(d.Name, homePrefix) && to.Table == constants.TableUser && to.ID == d.CreatorId && bits != auth.Admin {
			return ErrDenied
		}
		edge := tx.Where("from_table = ? AND auth_table = ? AND from_id = ? AND to_table = ? AND to_id = ?", constants.TableDrive, constants.TableDrive, id, to.Table, to.ID)
		if bits == 0 {
			return edge.Delete(&auth.Auth2Role{}).Error
		}
		membership := dorm.Table(tx, to.Table).Where("id = ?", to.ID)
		if to.Table == constants.TableUser {
			membership = dorm.Table(global.GetLocalGorm(), constants.TableUser2App).Where("from_id = ? AND to_id = ?", to.ID, c.GetContextAppId())
		}
		var count int64
		if e = membership.Count(&count).Error; e != nil {
			return e
		}
		if count == 0 {
			return ErrInvalid
		}
		var g auth.Auth2Role
		if e = edge.Find(&g).Error; e != nil {
			return e
		}
		if g.ID != "" {
			if g.AuthType == bits {
				return nil
			}
			return tx.Model(&g).Updates(map[string]any{"auth_type": bits, "updater_id": c.GetContextUserId()}).Error
		}
		g.FromTable, g.AuthTable = constants.TableDrive, constants.TableDrive
		g.FromId, g.ToTable, g.ToId, g.AuthType = id, to.Table, to.ID, bits
		g.CreatorId, g.UpdaterId = c.GetContextUserId(), c.GetContextUserId()
		return tx.Create(&g).Error
	}, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err == nil {
		auth.DelAuth2RoleCache(dorm.GetDbSchema(db), to.ID)
	}
	return err
}
