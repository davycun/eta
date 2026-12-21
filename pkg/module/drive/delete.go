package drive

import (
	"database/sql"
	"errors"
	"slices"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var ErrNotEmpty = errors.New("目录非空，递归删除需要显式指定 recursive=true")

type deleteRequest struct {
	Data []struct {
		ID        string `json:"id"`
		UpdatedAt int64  `json:"updated_at"`
	} `json:"data"`
	Recursive bool `json:"recursive"`
}
type deleteFilters struct {
	Filters   []driveFilter `json:"filters"`
	Recursive bool          `json:"recursive"`
}

func postDelete(c *ctx.Context, r deleteRequest) (any, error) {
	versions := make(map[string]int64, len(r.Data))
	for _, item := range r.Data {
		if item.ID == "" || item.UpdatedAt <= 0 || versions[item.ID] != 0 {
			return nil, ErrInvalid
		}
		versions[item.ID] = item.UpdatedAt
	}
	return nil, Delete(c, versions, r.Recursive)
}
func postDeleteFiltered(c *ctx.Context, r deleteFilters) (any, error) {
	where, err := parseSelection(r.Filters)
	if err != nil {
		return nil, err
	}
	return nil, DeleteByFilters(c, where, r.Recursive)
}

// Delete removes logical entries and direct grants only. The caller supplies
// the last observed updated_at for each explicitly selected entry.
func Delete(c *ctx.Context, versions map[string]int64, recursive bool) error {
	if len(versions) == 0 {
		return ErrInvalid
	}
	ids := make([]string, 0, len(versions))
	for id, v := range versions {
		if id == "" || v <= 0 {
			return ErrInvalid
		}
		ids = append(ids, id)
	}
	return deleteMatching(c, func(tx *gorm.DB) *gorm.DB { return tx.Where("id IN ?", ids) }, versions, recursive)
}

func DeleteByFilters(c *ctx.Context, where Selection, recursive bool) error {
	if !where.valid() {
		return ErrInvalid
	}
	return deleteMatching(c, where.apply, nil, recursive)
}

func deleteMatching(c *ctx.Context, selectRows func(*gorm.DB) *gorm.DB, versions map[string]int64, recursive bool) error {
	db, err := appDB(c)
	if err != nil {
		return err
	}
	var targets, subjects []string
	err = audited(c, db, "delete", &targets, func(tx *gorm.DB) error {
		var rows []Drive
		locked := func(q *gorm.DB) *gorm.DB { return q.Clauses(clause.Locking{Strength: "UPDATE"}).Order("id") }
		if e := locked(selectRows(tx)).Find(&rows).Error; e != nil {
			return e
		}
		if len(rows) == 0 || versions != nil && len(rows) != len(versions) {
			return ErrDenied
		}
		// A writer must lock the destination before creating or moving a child.
		// Read each next level after locking its parents to include preceding commits.
		seen := make(map[string]bool)
		for len(rows) > 0 {
			var parents []string
			for _, d := range rows {
				if seen[d.ID] {
					continue
				}
				seen[d.ID] = true
				targets = append(targets, d.ID)
				if e := check(c, tx, d, auth.Delete); e != nil {
					return e
				}
				if d.ParentID == "" {
					return ErrInvalid
				}
				if v, ok := versions[d.ID]; ok && v != d.UpdatedAt {
					return ErrConflict
				}
				if d.Type == Folder {
					parents = append(parents, d.ID)
				}
			}
			rows = nil
			for batch := range slices.Chunk(parents, 500) {
				var children []Drive
				q := locked(tx.Where("parent_id IN ?", batch))
				if !recursive {
					q = q.Limit(1)
				}
				if e := q.Find(&children).Error; e != nil {
					return e
				}
				if !recursive && len(children) > 0 {
					return ErrNotEmpty
				}
				rows = append(rows, children...)
			}
		}
		for batch := range slices.Chunk(targets, 500) {
			edges := tx.Model(&auth.Auth2Role{}).Where("auth_table = ? AND from_table = ? AND from_id IN ?", constants.TableDrive, constants.TableDrive, batch)
			var ids []string
			if e := edges.Session(&gorm.Session{}).Distinct("to_id").Pluck("to_id", &ids).Error; e != nil {
				return e
			}
			subjects = append(subjects, ids...)
			if e := edges.Delete(&auth.Auth2Role{}).Error; e != nil {
				return e
			}
			result := tx.Where("id IN ?", batch).Delete(&Drive{})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != int64(len(batch)) {
				return ErrConflict
			}
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err == nil {
		slices.Sort(subjects)
		for _, id := range slices.Compact(subjects) {
			auth.DelAuth2RoleCache(dorm.GetDbSchema(db), id)
		}
	}
	return err
}
