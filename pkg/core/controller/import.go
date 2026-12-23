package controller

import (
	"context"
	"net/http"
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/service"
	"github.com/gin-gonic/gin"
)

func (handler *DefaultController) Import(c *gin.Context) {
	var body struct {
		FileID    string `json:"file_id"`
		BatchSize *int   `json:"batch_size"`
	}
	if err := BindBodyWithoutValidate(c, &body); err != nil || body.FileID == "" {
		ProcessResult(c, nil, errs.NewClientError("请提供 file_id，batch_size 应为整数"))
		return
	}
	services := handler.GetModifyService(c)
	if len(services) != 1 {
		ProcessResult(c, nil, errs.NewClientError("导入需要唯一的目标数据库"))
		return
	}
	srv := services[0]
	// 请求结束后 Gin 会复用原始上下文，异步 Hook 只使用独立副本。
	gc := c.Copy()
	gc.Request = c.Request.Clone(context.Background())
	gc.Request.Body = http.NoBody
	gc.Request.URL.Path = strings.TrimSuffix(gc.Request.URL.Path, "/import") + "/create"
	gc.Request.RequestURI = gc.Request.URL.RequestURI()
	ctx.BindGinContext(srv.GetContext(), gc)
	var param dto.Param
	param.Data = service.ImportRequest{FileID: body.FileID, BatchSize: body.BatchSize, Creator: srv, Validate: func(p *dto.Param) error {
		return ValidateStructFields(p, true, ValidateFieldExcept...)
	}}
	var result dto.Result
	err := srv.Import(&param, &result)
	ProcessResult(c, &result, err)
}

func ImportProgress(c *gin.Context) {
	ct := ctx.GetContext(c)
	var task entity.DataTask
	if ct.GetContextUserId() == "" || ct.GetContextAppId() == "" || ct.GetAppGorm() == nil ||
		ct.GetAppGorm().Where("id = ? AND creator_id = ? AND name = ?", c.Param("id"), ct.GetContextUserId(), "XLSX 导入").Take(&task).Error != nil {
		Fail(c, 404, "导入任务不存在", nil)
		return
	}
	ProcessResult(c, &dto.Result{Data: task}, nil)
}
