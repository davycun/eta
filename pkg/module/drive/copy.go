package drive

import (
	"database/sql"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type copyRequest struct {
	ID       string `json:"id"`
	ParentID string `json:"parent_id"`
	Name     string `json:"name"`
}

func postCopy(c *ctx.Context, r copyRequest) (any, error) {
	d, err := CopyFile(c, r.ID, r.ParentID, r.Name)
	if err != nil {
		return nil, err
	}
	return Page{ParentID: d.ParentID, Total: 1, Data: []Entry{entry(d)}}, nil
}

// CopyFile shares the content, but starts with the destination's permissions.
// A copy never inherits the source's grants or multipart task identity.
func CopyFile(c *ctx.Context, id, parent, name string) (Drive, error) {
	db, err := appDB(c)
	if err != nil {
		return Drive{}, err
	}
	if id == "" || parent == "" {
		return Drive{}, ErrInvalid
	}
	var targets []string
	var result Drive
	err = audited(c, db, "copy", &targets, func(tx *gorm.DB) error {
		src, e := lookup(tx.Clauses(clause.Locking{Strength: "UPDATE"}), id)
		if e != nil {
			return e
		}
		targets = append(targets, src.ID)
		if !src.validFile() {
			return ErrDenied
		}
		if e = check(c, tx, src, auth.UsageWithRead); e != nil {
			return e
		}
		if _, e = destination(c, tx, parent); e != nil {
			return e
		}
		targets = append(targets, parent)
		if name == "" {
			name = src.Name
		}
		chosen, e := availableName(tx, parent, "", name, File)
		if e != nil {
			return e
		}
		result = Drive{Type: File, Name: chosen, ParentID: parent, FileID: src.FileID}
		result.CreatorId = c.GetContextUserId()
		result.UpdaterId = result.CreatorId
		if e = tx.Create(&result).Error; e != nil {
			return e
		}
		targets = append(targets, result.ID)
		return nil
	}, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return Drive{}, err
	}
	return result, nil
}
