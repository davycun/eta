package middleware

import (
	"fmt"
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/common/logger"
	"github.com/davycun/eta/pkg/common/utils"
	"github.com/davycun/eta/pkg/core/controller"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/eta/ecf"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/davycun/eta/pkg/module/template"
	"github.com/gin-gonic/gin"
)

func LoadTable(c *gin.Context) {
	var (
		db      = ctx.GetContext(c).GetContextGorm()
		method  = utils.GetHttpMethod(c)
		uriPath = utils.GetUrlPath(c)
	)
	if strings.HasPrefix(c.FullPath(), constants.TemplateDataBaseUrl+"/") {
		parseTemplate(c)
	} else if setting.IsIgnoreLoadTableUri(db, method, uriPath) {
		return
	} else if strings.HasPrefix(c.Request.RequestURI, constants.TemplateDataPrefix) {
		parseTemplate(c)
	} else {
		parseEntity(c)
	}
}

func parseEntity(c *gin.Context) {

	var (
		path  = utils.GetUrlPath(c)
		ct    = ctx.GetContext(c)
		appDb = ct.GetAppGorm()
	)

	ec, ok := ecf.GetEntityConfig(appDb, path)
	if !ok {
		logger.Warnf("not found the EntityConfig which base path is [%s]", path)
		return
	}
	iface.SetContextEntityConfig(ct, &ec)
}

func parseTemplate(c *gin.Context) {
	code := c.Param(constants.TemplateDataParam)
	if code == "" {
		controller.ProcessResult(c, nil, errs.NewClientError(fmt.Sprintf("missing route parameter %s", constants.TemplateDataParam)))
		return
	}
	ct := ctx.GetContext(c)
	tmpl, err := template.LoadByCode(ct.GetAppGorm(), code)
	if err != nil {
		controller.ProcessResult(c, nil, err)
		return
	}

	tb := tmpl.GetTable()
	if bcTb, b := setting.GetTableConfig(ct.GetAppGorm(), tb.GetTableName()); b {
		tb.Merge(&bcTb)
	}
	ec := &iface.EntityConfig{
		Table: *tb,
	}
	iface.SetContextEntityConfig(ct, ec)
	template.SetContextTemplate(ct, &tmpl)
}
