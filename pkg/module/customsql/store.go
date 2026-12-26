//go:build cgo

package customsql

import (
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"regexp"
	"time"
)

const resource = constants.TableSQLQuery

var identifier = regexp.MustCompile(`^[A-Za-z_][A-Za-z_0-9]{0,62}$`)

func (s *session) dept() string { d, _ := s.system["dept_id"].(string); return d }
func (s *session) base() entity.BaseEntity {
	dept, _ := s.system["dept_id"].(string)
	return entity.BaseEntity{ID: global.GenerateIDStr(), CreatedAt: ctype.NewLocalTimePrt(time.Now()), CreatorId: s.user, UpdaterId: s.user, CreatorDeptId: dept, UpdaterDeptId: dept}
}
func (s *session) table(name string) *gorm.DB {
	return dorm.Table(s.db, name).Where("app = ?", s.app)
}
func (s *session) can(d Query, mode auth.Type) bool {
	return d.App == s.app && (d.CreatorId == s.user || s.grants[d.ID]&mode == mode)
}
func (s *session) find(r Request, mode auth.Type, lock bool) (Query, error) {
	var d Query
	if (r.ID == "") == (r.Code == "") {
		return d, invalid
	}
	db := s.table(resource)
	if lock {
		db = db.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	if r.ID != "" {
		db = db.Where("id = ?", r.ID)
	} else {
		db = db.Where("code = ?", r.Code)
	}
	if db.Take(&d).Error != nil || !s.can(d, mode) {
		return Query{}, denied
	}
	return d, nil
}
func (s *session) version(id string, n int) (Version, error) {
	var v Version
	if n < 1 || s.table(constants.TableSQLVersion).Where("query_id = ? AND version = ?", id, n).Take(&v).Error != nil {
		return v, invalid
	}
	return v, nil
}
func (s *session) save(action string, r Request) (any, error) {
	var result any
	e := s.db.Transaction(func(tx *gorm.DB) error {
		u := *s
		u.db = tx
		// 目录树移动与定义归档互斥，防止并发产生孤儿节点。
		if e := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "customsql:"+s.app).Error; e != nil {
			return e
		}
		if action == "folder" || action == "remove_folder" || action == "save" {
			var folders []Folder
			if e := u.table(constants.TableSQLFolder).Find(&folders).Error; e != nil {
				return e
			}
			parents := map[string]string{}
			for _, f := range folders {
				parents[f.ID] = f.Parent
			}
			for p, n := r.Parent, 0; p != ""; n++ {
				next, ok := parents[p]
				if !ok || n >= len(parents) || (action == "folder" && p == r.ID) {
					return invalid
				}
				p = next
			}
			if action != "save" {
				f := Folder{App: s.app, Name: r.Name, Parent: r.Parent}
				if r.ID != "" {
					if u.table(constants.TableSQLFolder).Where("id=? AND creator_id=?", r.ID, s.user).Take(&f).Error != nil {
						return denied
					}
					f.Name = r.Name
					f.Parent = r.Parent
				}
				if action == "remove_folder" {
					if r.ID == "" {
						return invalid
					}
					for _, t := range []string{resource, constants.TableSQLFolder} {
						var n int64
						if u.table(t).Where("parent=?", r.ID).Count(&n).Error != nil || n != 0 {
							return invalid
						}
					}
					return u.table(constants.TableSQLFolder).Where("id=?", r.ID).Delete(&Folder{}).Error
				}
				if f.Name == "" {
					return invalid
				}
				result = &f
				if r.ID == "" {
					f.BaseEntity = s.base()
					return u.table(constants.TableSQLFolder).Create(&f).Error
				}
				f.UpdaterId = s.user
				f.UpdaterDeptId = s.dept()
				return u.table(constants.TableSQLFolder).Where("id=?", f.ID).Select("name", "parent", "updater_id", "updater_dept_id", "updated_at").Updates(&f).Error
			}
		}
		var d Query
		var e error
		create := action == "save" && r.ID == ""
		if create {
			d = Query{BaseEntity: s.base(), App: s.app, Code: r.Code}
		} else {
			mode := auth.Edit
			if action == "delete" {
				mode = auth.Delete
			}
			d, e = u.find(Request{ID: r.ID}, mode, true)
			if e != nil {
				return e
			}
		}
		if action == "delete" {
			if e = u.table(constants.TableSQLVersion).Where("query_id=?", d.ID).Delete(&Version{}).Error; e != nil {
				return e
			}
			return u.table(resource).Where("id=?", d.ID).Delete(&Query{}).Error
		}
		def := d.Draft
		switch action {
		case "save":
			if !identifier.MatchString(r.Code) || r.Code != d.Code || r.Name == "" || r.TTL < 0 || r.TTL > 86400 {
				return invalid
			}
			def = r.Definition
			d.Name = r.Name
			d.Parent = r.Parent
			d.Draft = def
		case "rollback":
			v, e := u.version(d.ID, r.Version)
			if e != nil {
				return e
			}
			def = v.Snapshot
		case "publish":
			r.Version = 0
		default:
			return invalid
		}
		q, e := compile(def.SQL, s.schema, nil, nil, true)
		if e != nil {
			return e
		}
		if !s.allow(q.tables) {
			return denied
		}
		if action != "save" {
			d.Version++
			v := Version{BaseEntity: s.base(), QueryID: d.ID, App: s.app, Version: d.Version, Snapshot: def, Note: r.Note, Source: r.Version}
			if e = u.table(constants.TableSQLVersion).Create(&v).Error; e != nil {
				return e
			}
		}
		result = &d
		if create {
			return u.table(resource).Create(&d).Error
		}
		d.UpdaterId = s.user
		d.UpdaterDeptId = s.dept()
		return u.table(resource).Where("id=?", d.ID).Select("name", "parent", "draft", "version", "updater_id", "updater_dept_id", "updated_at").Updates(&d).Error
	})
	return result, e
}

func (s *session) catalog(action string, r Request) (any, error) {
	switch action {
	case "list":
		var ds []Query
		var fs []Folder
		if e := s.table(resource).Order("name").Find(&ds).Error; e != nil {
			return nil, e
		}
		if e := s.table(constants.TableSQLFolder).Order("name").Find(&fs).Error; e != nil {
			return nil, e
		}
		visible := []Query{}
		for _, d := range ds {
			if s.can(d, auth.Read) || s.can(d, auth.Usage) {
				visible = append(visible, d)
			}
		}
		return map[string]any{"folders": fs, "queries": visible}, nil
	case "detail", "history":
		d, e := s.find(r, auth.Read, false)
		if e != nil {
			return nil, e
		}
		if action == "detail" {
			return struct {
				Query
				Draft Definition `json:"draft"`
			}{d, d.Draft}, nil
		}
		var vs []Version
		e = s.table(constants.TableSQLVersion).Where("query_id=?", d.ID).Order("version desc").Find(&vs).Error
		return vs, e
	case "logs":
		var logs []ExecutionLog
		db := s.table(constants.TableSQLLog)
		if r.ID != "" {
			db = db.Where("query_id=?", r.ID)
		}
		if r.Actor != "" {
			db = db.Where("creator_id=?", r.Actor)
		}
		if r.Since != nil {
			db = db.Where("created_at>=?", *r.Since)
		}
		if r.Status != "" {
			db = db.Where("status=?", r.Status)
		}
		e := db.Order("created_at desc").Limit(200).Find(&logs).Error
		return logs, e
	}
	return s.save(action, r)
}
