package plugin_auth

import (
	"fmt"
	"net/http"
	"time"

	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/core/service/hook"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/template"
)

// Set at startup. Limits apply to direct public submissions per APP, form and IP.
var PublicSubmissionLimits = struct{ Rows, PerMinute int }{1, 60}

func publicInsert(cfg *hook.SrvConfig) error {
	c := cfg.Ctx.GetGinContext()
	if c == nil || c.Request.Method != http.MethodPost || c.FullPath() != constants.TemplateDataBaseUrl+"/create" || len(cfg.Values) < 1 || len(cfg.Values) > PublicSubmissionLimits.Rows {
		return errs.NoPermission
	}
	for _, v := range cfg.Values {
		for _, name := range []string{"ID", "EID", "CreatorId", "CreatorDeptId", "UpdaterId", "UpdaterDeptId", "FieldUpdater", "FieldUpdaterIds", "CreatedAt", "UpdatedAt"} {
			if f := v.FieldByName(name); f.IsValid() && !f.IsZero() {
				return errs.NoPermission
			}
		}
	}
	r := global.GetRedis()
	if r == nil {
		return errs.NoPermission
	}
	key := fmt.Sprintf("eta:form:%s:%s:%s:%d", cfg.Ctx.GetContextAppId(), template.GetContextTemplate(cfg.Ctx).ID, c.RemoteIP(), time.Now().Unix()/60)
	pipe := r.TxPipeline()
	ctx := c.Request.Context()
	count := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, 2*time.Minute)
	if _, err := pipe.Exec(ctx); err != nil {
		return err
	}
	if count.Val() > int64(PublicSubmissionLimits.PerMinute) {
		return errs.NoPermission
	}
	cfg.MinimalResponse = true
	return nil
}
