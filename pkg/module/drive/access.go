package drive

import (
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/file"
	"gorm.io/gorm"
)

func (d Drive) validFile() bool { return d.Type == File && d.FileID != nil && *d.FileID != "" }

// CheckFilePermission checks a selection before attaching Drive files to a business record.
func CheckFilePermission(c *ctx.Context, ids []string) error {
	db, err := appDB(c)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return ErrDenied
	}
	var targets []string
	return audited(c, db, "select", &targets, func(tx *gorm.DB) error {
		for _, id := range ids {
			d, err := lookup(tx, id)
			if err != nil {
				return err
			}
			targets = append(targets, d.ID)
			if !d.validFile() {
				return ErrDenied
			}
			if err = check(c, tx, d, auth.UsageWithRead); err != nil {
				return err
			}
		}
		return nil
	})
}

// IssueAccessURL is only for callers that already authorized the business
// record and resolved driveID from its attachment. Never expose it as a route.
func IssueAccessURL(c *ctx.Context, driveID string, purpose file.Purpose, mode file.Mode) (file.Access, error) {
	db, err := appDB(c)
	if err != nil {
		return file.Access{}, err
	}
	d, err := lookup(db, driveID)
	if err != nil {
		return file.Access{}, err
	}
	if !d.validFile() {
		return file.Access{}, ErrDenied
	}
	return file.IssueAccessURL(c, *d.FileID, purpose, mode)
}
