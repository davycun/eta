package drive

import (
	"database/sql"
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"gorm.io/gorm"
)

const (
	Personal = "personal"
	Team     = "team"
	Shared   = "shared"
	Children = "children"
)

type Query struct {
	View     string `json:"view"`
	ParentID string `json:"parent_id"`
	Keyword  string `json:"keyword"`
	PageNum  int    `json:"page_num"`
	PageSize int    `json:"page_size"`
}

// Entry omits physical references and ancestor information.
type Entry struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Type        int    `json:"type"`
	UpdatedAt   int64  `json:"updated_at"`
	InheritAuth bool   `json:"inherit_auth"`
}

type Page struct {
	ParentID string  `json:"parent_id,omitempty"`
	Data     []Entry `json:"data"`
	Total    int64   `json:"total"`
}

// List returns an entry view or one level of an authorized folder.
func List(c *ctx.Context, in Query) (Page, error) {
	db, err := appDB(c)
	if err != nil {
		return Page{}, err
	}
	if in.PageNum == 0 {
		in.PageNum = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	if in.PageNum < 1 || in.PageSize < 1 || in.PageSize > 200 || in.PageNum-1 > int(^uint(0)>>1)/in.PageSize {
		return Page{}, ErrInvalid
	}
	if (in.View == Children) != (in.ParentID != "") {
		return Page{}, ErrInvalid
	}
	switch in.View {
	case Personal:
		// A concurrent creator can commit between the insert and the lookup.
		// Initialize under read committed before opening the pagination snapshot.
		err = db.Transaction(func(tx *gorm.DB) error {
			root, e := personalRoot(c, tx)
			in.ParentID = root.ID
			return e
		})
		if err != nil {
			return Page{}, err
		}
	case Team, Shared, Children:
	default:
		return Page{}, ErrInvalid
	}
	page := Page{ParentID: in.ParentID, Data: []Entry{}}
	var targets []string
	err = audited(c, db, "list."+in.View, &targets, func(tx *gorm.DB) error {
		if in.ParentID != "" {
			parent, e := lookup(tx, in.ParentID)
			if e != nil {
				return e
			}
			targets = append(targets, parent.ID)
			if e = check(c, tx, parent, auth.Read); e != nil {
				return e
			}
			if parent.Type != Folder {
				return ErrInvalid
			}
		}
		q, e := visible(c, tx, in)
		if e != nil {
			return e
		}
		if k := strings.TrimSpace(in.Keyword); k != "" {
			escaped := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(k)
			if in.View == Shared {
				q = q.Where("(CASE WHEN parent_id = '' AND name LIKE ? THEN ? ELSE name END) LIKE ? ESCAPE '!'", homePrefix+"%", "我的文件", "%"+escaped+"%")
			} else {
				q = q.Where("name LIKE ? ESCAPE '!'", "%"+escaped+"%")
			}
		}
		if e = q.Count(&page.Total).Error; e != nil {
			return e
		}
		var rows []Drive
		if e = q.Order("type, name, id").Limit(in.PageSize).Offset((in.PageNum - 1) * in.PageSize).Find(&rows).Error; e != nil {
			return e
		}
		for _, d := range rows {
			targets = append(targets, d.ID)
			page.Data = append(page.Data, entry(d))
		}
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return Page{}, err
	}
	return page, nil
}

// Once parent Read is verified, an immediate child needs either inheritance
// or its own Read grant. Apply the child's data scopes independently.
func visible(c *ctx.Context, tx *gorm.DB, in Query) (*gorm.DB, error) {
	q := tx.Model(&Drive{})
	direct := subjectGrants(c, tx).Select("from_id").Where("from_table = ? AND (auth_type & ?) = ?", constants.TableDrive, auth.Read, auth.Read)
	switch in.View {
	case Shared:
		direct = direct.Where("to_table = ? AND to_id = ?", constants.TableUser, c.GetContextUserId())
		q = q.Where("id IN (?)", direct).Where("parent_id <> ? OR name <> ?", "", homePrefix+c.GetContextUserId())
	case Team:
		q = q.Where("parent_id = ? AND type = ? AND name NOT LIKE ?", "", Folder, homePrefix+"%")
		if !c.GetContextIsManager() {
			q = q.Where("id IN (?)", direct)
		}
	default:
		q = q.Where("parent_id = ?", in.ParentID)
		if !c.GetContextIsManager() {
			q = q.Where("inherit_auth = ? OR id IN (?)", true, direct)
		}
	}
	if c.GetContextIsManager() {
		return q, nil
	}
	var grants []auth.Auth2Role
	if err := subjectGrants(c, tx).Where("from_table = ? AND (auth_type & ?) = ?", constants.TablePermission, auth.Read, auth.Read).Find(&grants).Error; err != nil {
		return nil, err
	}
	scopes := map[string]auth.Type{}
	for _, g := range grants {
		scopes[g.FromId] = auth.Read
	}
	return applyScopes(tx, q, auth.Read, scopes)
}

func entry(d Drive) Entry {
	return Entry{ID: d.ID, Name: displayName(d), Type: d.Type, UpdatedAt: d.UpdatedAt, InheritAuth: d.InheritAuth != nil && *d.InheritAuth}
}
