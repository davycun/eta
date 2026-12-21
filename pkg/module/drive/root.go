package drive

import (
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// The slash is reserved by availableName. The existing (parent_id,name)
// constraint serializes first visits, including across server processes.
const homePrefix = "@home/"

func personalRoot(c *ctx.Context, tx *gorm.DB) (Drive, error) {
	uid := c.GetContextUserId()
	name := homePrefix + uid
	var root Drive
	find := func() error { return tx.Where("parent_id = ? AND name = ?", "", name).Find(&root).Error }
	if err := find(); err != nil {
		return Drive{}, err
	}
	if root.ID == "" {
		fresh := Drive{Name: name, Type: Folder}
		fresh.CreatorId, fresh.UpdaterId = uid, uid
		r := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "parent_id"}, {Name: "name"}}, DoNothing: true}).Create(&fresh)
		if r.Error != nil {
			return Drive{}, r.Error
		}
		if r.RowsAffected == 1 {
			g := auth.Auth2Role{FromTable: constants.TableDrive, AuthTable: constants.TableDrive, ToTable: constants.TableUser, AuthType: auth.Admin}
			g.FromId, g.ToId = fresh.ID, uid
			if err := tx.Create(&g).Error; err != nil {
				return Drive{}, err
			}
			root = fresh
		} else if err := find(); err != nil {
			return Drive{}, err
		}
	}
	if root.ID == "" || root.Type != Folder || root.CreatorId != uid {
		return Drive{}, ErrDenied
	}
	return root, nil
}

// CreateTeamRoot creates a top-level directory. Membership is granted separately.
func CreateTeamRoot(c *ctx.Context, name string) (Drive, error) {
	db, err := appDB(c)
	if err != nil {
		return Drive{}, err
	}
	if !c.GetContextIsManager() {
		return Drive{}, ErrDenied
	}
	return createFolder(c, db, "", name)
}

func displayName(d Drive) string {
	if d.ParentID == "" && strings.HasPrefix(d.Name, homePrefix) {
		return "我的文件"
	}
	return d.Name
}
