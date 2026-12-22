package drive

import (
	"database/sql"
	"errors"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/module/optlog"
	"gorm.io/gorm"
)

// Commit successful manager operations and their audit rows together.
// Write failures outside the rolled-back operation. Never log request bodies.
func audited(c *ctx.Context, db *gorm.DB, action string, targets *[]string, fn func(*gorm.DB) error, opts ...*sql.TxOptions) error {
	if !c.GetContextIsManager() {
		return db.Transaction(fn, opts...)
	}
	return withAudit(c, db, action, "", targets, fn, opts...)
}

func withAudit(c *ctx.Context, db *gorm.DB, action, detail string, targets *[]string, fn func(*gorm.DB) error, opts ...*sql.TxOptions) error {
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := fn(tx); err != nil {
			return err
		}
		return writeAudit(c, tx, action, detail, *targets, "success")
	}, opts...)
	if err != nil {
		return errors.Join(err, writeAudit(c, db, action, detail, *targets, "failure"))
	}
	return nil
}

func writeAudit(c *ctx.Context, tx *gorm.DB, action, detail string, ids []string, status string) error {
	if len(ids) == 0 {
		ids = []string{"drive"}
	}
	logs := make([]optlog.OptLog, 0, len(ids))
	for _, id := range ids {
		logs = append(logs, optlog.OptLog{OptUserId: c.GetContextUserId(), OptDeptId: c.GetContextCurrentDeptId(), OptType: "drive." + action, OptTarget: id, OptContent: detail,
			OptTime: ctype.NewLocalTime(time.Now()), RsStatus: status})
	}
	return tx.CreateInBatches(&logs, 100).Error
}
