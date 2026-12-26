package menu_srv

import (
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/utils"
	"github.com/davycun/eta/pkg/core/controller"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/module/menu"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/gin-gonic/gin"
	"strings"
)

func ApiCallAuth(c *gin.Context) {
	uri := utils.GetUrlPath(c)
	checkAPI(c, uri)
	if !c.IsAborted() && c.Request.Method == "POST" && strings.HasSuffix(c.FullPath(), "/export") {
		base := strings.TrimSuffix(c.FullPath(), "/export")
		if ec, ok := iface.GetEntityConfigByUrl(base); ok && base != "/sql" && strings.Trim(ec.BaseUrl, "/") == strings.Trim(base, "/") {
			checkAPI(c, strings.TrimSuffix(uri, "/export")+"/query")
		}
	}
	// 导入按行调用新增，菜单应同时允许这两个操作。
	if !c.IsAborted() && c.Request.Method == "POST" && strings.HasSuffix(c.FullPath(), "/import") {
		base := strings.TrimSuffix(c.FullPath(), "/import")
		if ec, ok := iface.GetEntityConfigByUrl(base); ok && strings.Trim(ec.BaseUrl, "/") == strings.Trim(base, "/") {
			checkAPI(c, strings.TrimSuffix(uri, "/import")+"/create")
		}
	}
}

// CheckExport rechecks both target menu permissions before download.
func CheckExport(c *gin.Context, route string) {
	checkAPI(c, route)
	if !c.IsAborted() {
		checkAPI(c, strings.TrimSuffix(route, "/export")+"/query")
	}
}

func checkAPI(c *gin.Context, uri string) {
	var (
		ct     = ctx.GetContext(c)
		method = utils.GetHttpMethod(c)
	)

	if ct.GetContextIsManager() || setting.IsIgnoreTokenUri(nil, method, uri) || setting.IsIgnoreAuthUri(nil, method, uri) {
		return
	}

	if setting.IsAdminUri(nil, method, uri) && !ct.GetContextIsManager() {
		controller.Fail(c, 403, "非超级管理员禁止操作", nil)
		return
	}

	mn, err := menu.LoadMenuByUserId(ct)
	if err != nil {
		controller.Fail(c, 500, err.Error(), nil)
		return
	}
	//如果没有设置就都放过
	if len(mn) < 1 {
		return
	}

	for _, val := range mn {
		if c.Request.Method == "POST" && strings.HasPrefix(uri, "/sql/") && val.Api.AllowsSQL(uri) {
			return
		}
		for _, v := range val.Api {
			mtd := strings.ToLower(v.Method)
			if utils.IsMatchedUri(uri, v.Uri) && (mtd == "" || strings.Contains(mtd, "*") || strings.Contains(mtd, strings.ToLower(c.Request.Method))) {
				return
			}
		}
	}
	controller.Fail(c, 403, "无权访问", nil)
}
