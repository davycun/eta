package drive

import (
	"database/sql"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrConflict = errors.New("Drive 记录已变化，请刷新")

var ErrInvalid = errors.New("无效的 Drive 操作")

func availableName(db *gorm.DB, parent, id, name string, kind int) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\\x00") {
		return "", ErrInvalid
	}
	ext := ""
	if kind == File {
		if e := path.Ext(name); e != name && e != "." {
			ext = e
		}
	}
	base := strings.TrimSuffix(name, ext)
	candidate := name
	for n := 2; ; n++ {
		var count int64
		if err := db.Model(&Drive{}).Where("parent_id = ? AND name = ? AND id <> ?", parent, candidate, id).Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return candidate, nil
		}
		candidate = fmt.Sprintf("%s (%d)%s", base, n, ext)
	}
}

func destination(c *ctx.Context, db *gorm.DB, id string) (Drive, error) {
	d, err := lookup(db.Clauses(clause.Locking{Strength: "UPDATE"}), id)
	if err != nil {
		return Drive{}, err
	}
	if d.Type != Folder {
		return Drive{}, ErrInvalid
	}
	return d, check(c, db, d, auth.Create)
}

func CreateFolder(c *ctx.Context, parentID, name string) (Drive, error) {
	db, err := appDB(c)
	if err != nil {
		return Drive{}, err
	}
	if parentID == "" {
		return Drive{}, ErrInvalid
	}
	return createFolder(c, db, parentID, name)
}

func createFolder(c *ctx.Context, db *gorm.DB, parentID, name string) (Drive, error) {
	d := Drive{ParentID: parentID, Type: Folder}
	d.CreatorId = c.GetContextUserId()
	d.UpdaterId = d.CreatorId
	var targets []string
	err := audited(c, db, "create", &targets, func(tx *gorm.DB) error {
		if parentID != "" {
			parent, e := destination(c, tx, parentID)
			if e != nil {
				return e
			}
			targets = append(targets, parent.ID)
		}
		chosen, e := availableName(tx, parentID, "", name, Folder)
		if e != nil {
			return e
		}
		d.Name = chosen
		if e := tx.Create(&d).Error; e != nil {
			return e
		}
		targets = append(targets, d.ID)
		return nil
	})
	if err != nil {
		return Drive{}, err
	}
	return d, nil
}

// Patch is shared by record updates and updates of a selected batch.
type Patch struct {
	Name        *string `json:"name"`
	ParentID    *string `json:"parent_id"`
	InheritAuth *bool   `json:"inherit_auth"`
}

// expands checks for new grants inherited through the destination. A child
// that stops inheritance is unaffected, all other descendants inherit at most
// the new bits on the moved object.
func expands(db *gorm.DB, d, parent Drive) (bool, error) {
	old, err := pathIDs(db, d, false)
	if err != nil {
		return false, err
	}
	next, err := pathIDs(db, parent, false)
	if err != nil {
		return false, err
	}
	var grants []auth.Auth2Role
	err = db.Where("auth_table = ? AND from_table = ? AND from_id IN ?", constants.TableDrive, constants.TableDrive, slices.Concat(old, next)).Find(&grants).Error
	if err != nil {
		return false, err
	}
	type subject struct{ table, id string }
	prior := map[subject]auth.Type{}
	for _, g := range grants {
		if slices.Contains(old, g.FromId) {
			prior[subject{g.ToTable, g.ToId}] |= g.AuthType
		}
	}
	for _, g := range grants {
		if slices.Contains(next, g.FromId) && g.AuthType&^prior[subject{g.ToTable, g.ToId}] != 0 {
			return true, nil
		}
	}
	return false, nil
}

func authorizePatch(c *ctx.Context, tx *gorm.DB, d Drive, p Patch) error {
	if d.ParentID == "" {
		return ErrInvalid
	}
	var need auth.Type
	if p.Name != nil || p.ParentID != nil {
		need |= auth.Edit
	}
	if p.InheritAuth != nil {
		need |= auth.Admin
	}
	if need == 0 {
		return ErrInvalid
	}
	if err := check(c, tx, d, need); err != nil {
		return err
	}
	if p.ParentID == nil {
		return nil
	}
	src, err := lookup(tx, d.ParentID)
	if err != nil {
		return err
	}
	if src.Type != Folder {
		return ErrInvalid
	}
	if err = check(c, tx, src, auth.Edit); err != nil {
		return err
	}
	dst, err := destination(c, tx, *p.ParentID)
	if err != nil {
		return err
	}
	ancestors, err := pathIDs(tx, dst, true)
	if err != nil {
		return err
	}
	if slices.Contains(ancestors, d.ID) {
		return ErrInvalid
	}
	if need != auth.Admin && d.InheritAuth != nil && *d.InheritAuth && !c.GetContextIsManager() {
		wider, err := expands(tx, d, dst)
		if err != nil {
			return err
		}
		if wider {
			return check(c, tx, d, auth.Admin)
		}
	}
	return nil
}

// Update checks every original record before performing any writes. Supplying
// a version for each ID enables optimistic concurrency checks.
func Update(c *ctx.Context, ids []string, versions map[string]int64, p Patch) error {
	if len(ids) == 0 {
		return ErrInvalid
	}
	return updateMatching(c, func(tx *gorm.DB) *gorm.DB { return tx.Where("id IN ?", ids) }, len(ids), versions, func(string) Patch { return p })
}

// Selection limits conditional writes to explicit criteria. All supplied
// conditions must match. Never pass request expressions straight to GORM.
type Selection struct {
	ParentID string
	Name     string
	Type     int
}

func (where Selection) valid() bool {
	return where != (Selection{}) && (where.Type == 0 || where.Type == File || where.Type == Folder)
}
func (where Selection) apply(q *gorm.DB) *gorm.DB {
	if where.ParentID != "" {
		q = q.Where("parent_id = ?", where.ParentID)
	}
	if where.Name != "" {
		q = q.Where("name = ?", where.Name)
	}
	if where.Type != 0 {
		q = q.Where("type = ?", where.Type)
	}
	return q
}
func UpdateByFilters(c *ctx.Context, where Selection, p Patch) error {
	if !where.valid() {
		return ErrInvalid
	}
	return updateMatching(c, where.apply, 0, nil, func(string) Patch { return p })
}

func updateMatching(c *ctx.Context, selectRows func(*gorm.DB) *gorm.DB, expected int, versions map[string]int64, patch func(string) Patch) error {
	db, err := appDB(c)
	if err != nil {
		return err
	}
	var targets []string
	return audited(c, db, "update", &targets, func(tx *gorm.DB) error {
		var rows []Drive
		if err := selectRows(tx).Clauses(clause.Locking{Strength: "UPDATE"}).Order("id").Find(&rows).Error; err != nil {
			return err
		}
		if len(rows) == 0 || expected != 0 && len(rows) != expected {
			return ErrDenied
		}
		for _, d := range rows {
			targets = append(targets, d.ID)
			if err := authorizePatch(c, tx, d, patch(d.ID)); err != nil {
				return err
			}
			if versions != nil && versions[d.ID] != d.UpdatedAt {
				return ErrConflict
			}
		}
		for i, d := range rows {
			p := patch(d.ID)
			// A preceding move may have changed the destination ancestry.
			if i > 0 && p.ParentID != nil {
				if err := authorizePatch(c, tx, d, p); err != nil {
					return err
				}
			}
			fields := map[string]any{"updater_id": c.GetContextUserId(), "updated_at": max(time.Now().UnixMilli(), d.UpdatedAt+1)}
			if p.ParentID != nil {
				d.ParentID = *p.ParentID
				fields["parent_id"] = d.ParentID
			}
			if p.InheritAuth != nil {
				fields["inherit_auth"] = *p.InheritAuth
			}
			if p.Name != nil {
				d.Name = *p.Name
			}
			if p.Name != nil || p.ParentID != nil {
				name, err := availableName(tx, d.ParentID, d.ID, d.Name, d.Type)
				if err != nil {
					return err
				}
				fields["name"] = name
			}
			if err := tx.Model(&d).Updates(fields).Error; err != nil {
				return err
			}
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelSerializable})
}
