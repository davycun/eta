package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/service"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/eta/ecf"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/davycun/eta/pkg/module/template"
	"github.com/gin-gonic/gin"
)

// Detach before returning the HTTP request. A worker must not share mutable
// Gin keys, parameters or a service instance with another worker.
func exportRequest(c *gin.Context, h *DefaultController, input service.ExportInput, route, code string) service.ExportRequest {
	base := c.Copy()
	base.Request = c.Request.Clone(context.Background())
	base.Request.Body = http.NoBody
	base.Request.URL.Path = strings.TrimSuffix(route, "/export") + "/query"
	base.Request.URL.RawPath = ""
	base.Request.URL.RawQuery = ""
	base.Request.RequestURI = base.Request.URL.RequestURI()
	ct := ctx.GetContext(c).Clone()
	ctx.BindGinContext(ct, base)
	ec := *ecf.GetContextEntityConfig(ct)
	return service.ExportRequest{ExportInput: input, Route: route, Code: code, NewQuery: func() iface.Service {
		gc := base.Copy()
		gc.Params = nil
		if code != "" {
			gc.Params = gin.Params{{Key: constants.TemplateDataParam, Value: code}}
		}
		gc.Request = base.Request.Clone(context.Background())
		local := ct.Clone()
		ctx.BindGinContext(local, gc)
		cfg := ec
		ecf.SetContextEntityConfig(local, &cfg)
		return h.GetRetrieveService(gc)
	}}
}

func (h *DefaultController) Export(c *gin.Context) {
	var input service.ExportInput
	var raw []byte
	var err error
	if value, ok := c.Get(gin.BodyBytesKey); ok {
		raw, _ = value.([]byte)
	}
	if raw == nil {
		raw, err = c.GetRawData()
		c.Set(gin.BodyBytesKey, raw)
	}

	raw = bytes.TrimSpace(raw)
	if err != nil || !json.Valid(raw) || raw[0] != '{' {
		Fail(c, 400, "请提交导出参数对象", nil)
		return
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if dec.Decode(&input) != nil {
		Fail(c, 400, "导出参数不支持或格式无效", nil)
		return
	}
	if ecf.GetContextEntityConfig(ctx.GetContext(c)) == nil {
		Fail(c, 400, "导出目标不存在", nil)
		return
	}
	q := exportRequest(c, h, input, c.Request.URL.Path, c.Param(constants.TemplateDataParam))
	var p dto.Param
	p.Data = q
	var rs dto.Result
	srv := q.NewQuery()
	err = srv.Export(&p, &rs)
	ProcessResult(c, &rs, err)
}

func exportTask(c *gin.Context) (entity.DataTask, bool) {
	ct := ctx.GetContext(c)
	var t entity.DataTask
	if ct.GetAppGorm() == nil || ct.GetContextAppId() == "" || ct.GetContextUserId() == "" ||
		ct.GetAppGorm().Where("id = ? AND creator_id = ? AND name = ?", c.Param("id"), ct.GetContextUserId(), service.ExportTaskName).Take(&t).Error != nil {
		Fail(c, 404, "导出任务不存在", nil)
		return t, false
	}
	return t, true
}

func ExportProgress(c *gin.Context) {
	t, ok := exportTask(c)
	if !ok {
		return
	}
	data := gin.H{"id": t.ID, "tbl": t.Tbl, "status": t.Status, "total": t.Total, "processed_count": t.ProcessedCount}
	if t.Status == entity.DataTaskFailed {
		data["fail_reason"] = t.FailReason
	}
	Success(c, &dto.Result{Data: data})
}

func ExportDownload(check func(*gin.Context, string)) gin.HandlerFunc {
	return func(c *gin.Context) {
		t, ok := exportTask(c)
		if !ok {
			return
		}
		if t.Status != entity.DataTaskFinished {
			Fail(c, 409, "导出尚未完成或已失败", nil)
			return
		}
		ct := ctx.GetContext(c)
		db := ct.GetAppGorm()
		var a entity.ExportArtifact
		if db.Where("id = ? AND owner = ? AND app = ?", t.ID, ct.GetContextUserId(), ct.GetContextAppId()).Take(&a).Error != nil || a.ExpiresAt <= time.Now().UnixMilli() {
			Fail(c, 410, "导出结果已过期或不可用", nil)
			return
		}
		check(c, a.Route)
		if c.IsAborted() {
			return
		}
		var input service.ExportInput
		dec := json.NewDecoder(strings.NewReader(a.RequestJSON))
		dec.UseNumber()
		if dec.Decode(&input) != nil {
			Fail(c, 410, "导出数据不可用", nil)
			return
		}
		key := a.Route
		if a.Code != "" {
			key = constants.TemplateDataBaseUrl
		}
		registered, ok := iface.GetEntityConfigByUrl(key)
		if !ok {
			Fail(c, 403, "导出目标不可用", nil)
			return
		}
		ec, ok := ecf.GetEntityConfig(db, key)
		if a.Code != "" {
			tmpl, err := template.LoadByCode(db, a.Code)
			if err != nil {
				Fail(c, 403, "导出目标不可用", nil)
				return
			}
			tb := tmpl.GetTable()
			if cfg, found := setting.GetTableConfig(db, tb.GetTableName()); found {
				tb.Merge(&cfg)
			}
			ec = iface.EntityConfig{Table: *tb}
			template.SetContextTemplate(ct, &tmpl)
			ok = true
		}
		if !ok || ec.GetTableName() != a.Target {
			Fail(c, 403, "导出目标不可用", nil)
			return
		}
		ecf.SetContextEntityConfig(ct, &ec)
		h := &DefaultController{NewService: service.NewServiceFactory(registered)}
		q := exportRequest(c, h, input, a.Route, a.Code)
		f, err := service.OpenExport(c.Request.Context(), q.NewQuery(), a, t, q)
		if err == service.ErrExportBusy {
			Fail(c, 429, err.Error(), nil)
			return
		}
		if err != nil {
			Fail(c, 403, "导出数据或权限已变化，请重新导出", nil)
			return
		}
		defer f.Close()
		name := strings.TrimSuffix(input.Name, ".xlsx") + ".xlsx"
		c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": name}))
		c.Header("Cache-Control", "private, no-store")
		c.DataFromReader(200, a.Size, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", f, nil)
	}
}
