package middleware

import (
	"net/http"
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/utils"
	"github.com/davycun/eta/pkg/core/controller"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/app"
	"github.com/davycun/eta/pkg/module/authorize"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/davycun/eta/pkg/module/template"
	"github.com/gin-gonic/gin"
)

func Auth(c *gin.Context) {
	var (
		uri    = utils.GetUrlPath(c)
		method = c.Request.Method
	)
	ct := ctx.GetContext(c)
	direct := method == http.MethodPost && c.FullPath() == constants.TemplateDataBaseUrl+"/create"
	protected := strings.HasPrefix(c.FullPath(), constants.TemplateDataPrefix+"/") || strings.HasPrefix(c.FullPath(), "/template/") || strings.HasPrefix(c.FullPath(), "/template_history/")
	if !protected && setting.IsIgnoreTokenUri(nil, method, uri) {
		initIgnoreApiContext(c)
		return
	}

	token := ctx.GetToken(ct)
	if direct && token == "" {
		id := c.GetHeader(constants.HeaderAppId)
		if id == "" {
			controller.Fail(c, 401, "缺少 APP", nil)
			return
		}
		ap, err := app.LoadAppById(global.GetLocalGorm(), id)
		if err != nil || ap.ID != id {
			controller.Fail(c, 401, "无效 APP", nil)
			return
		}
		db, err := global.LoadGormSetAppId(id, ap.GetDatabase())
		if err != nil || db == nil {
			controller.Fail(c, 401, "无效 APP", nil)
			return
		}
		ct.SetContextAppId(id)
		app.SetContextApp(ct, &ap)
		ct.SetAppGorm(db)
		ct.SetContextGorm(db)
		defer ctx.CleanCurrentContext(c)
	} else if token == "" {
		controller.Fail(c, 401, "非法访问", nil)
		return
	} else {
		authorize.Authorize(ct)
		defer ctx.CleanCurrentContext(c)
		if c.IsAborted() {
			return
		}
	}
	if direct {
		t, err := template.LoadByCode(ct.GetAppGorm(), c.Param(constants.TemplateDataParam))
		if err == nil && t.Type == "public" && !ct.GetContextIsManager() && (token == "" || t.CreatorId != ct.GetContextUserId()) {
			template.MarkPublicSubmission(ct, t.ID)
		} else if token == "" {
			controller.Fail(c, 401, "需要登录", nil)
			return
		}
	}
	c.Next()
}

// 解决确保那些不需要权限的接口，导致没有经过Auth的上下文初始化导致的问题
func initIgnoreApiContext(c *gin.Context) {
	var (
		ct    = ctx.GetContext(c)
		appId = ct.GetContextAppId()
	)
	if appId == "" {
		appId = c.GetHeader(constants.HeaderAppId)
	}

	if appId != "" {
		ct.SetContextAppId(appId)
		ap, err := app.LoadAppById(global.GetLocalGorm(), appId)
		if err != nil {
			controller.ProcessResult(c, nil, err)
			return
		}
		app.SetContextApp(ct, &ap)
		appDb, err := global.LoadGormSetAppId(ap.ID, ap.GetDatabase())
		if err != nil {
			controller.ProcessResult(c, nil, err)
			return
		}
		if appDb != nil {
			ct.SetAppGorm(appDb)
			ct.SetContextGorm(appDb)
		}
	} else {
		ct.SetContextGorm(global.GetLocalGorm())
	}
}
