package file

import (
	"errors"
	"path"
	"strconv"
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/core/controller"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// The direct HTTP service cannot inspect or finish tasks owned by Drive.
const directTarget = "file:direct"

func registerUploads(engine *gin.Engine) {
	group := engine.Group("/file/upload")
	group.POST("", uploadBody)
	group.POST("/init", initDirectUpload)
	group.POST("/part", uploadPartBody)
	group.POST("/progress", progressOrComplete)
	group.POST("/complete", progressOrComplete)
}

func UploadFailure(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrCommitUncertain):
		controller.Fail(c, 503, "提交结果待确认，请核对进度", nil)
	case errors.Is(err, ErrUploadExpired):
		controller.Fail(c, 410, "上传任务已过期", nil)
	case errors.Is(err, gorm.ErrRecordNotFound):
		controller.Fail(c, 404, "上传任务不存在", nil)
	case errors.Is(err, ErrMissingParts), errors.Is(err, ErrPartConflict):
		controller.Fail(c, 409, "分片缺失或内容冲突", nil)
	case errors.Is(err, ErrInvalidUpload), errors.Is(err, storage.ErrSizeMismatch), errors.Is(err, ErrDigestMismatch), errors.Is(err, ErrTypeDenied):
		controller.Fail(c, 400, "请检查上传参数、文件类型、大小和摘要", nil)
	default:
		controller.Fail(c, 500, "文件上传失败", nil)
	}
}

func ValidName(name string) bool {
	trimmed := strings.TrimSpace(name)
	return trimmed != "" && !strings.ContainsAny(name, "/\\\x00\r\n") && trimmed != "." && trimmed != ".."
}

func initDirectUpload(c *gin.Context) {
	var req struct {
		Name   string `json:"name"`
		Size   *int64 `json:"size"`
		SHA256 string `json:"sha256"`
	}
	if controller.BindBody(c, &req) != nil || req.Size == nil || !ValidName(req.Name) {
		UploadFailure(c, ErrInvalidUpload)
		return
	}
	ct := ctx.GetContext(c)
	plan, err := InitUpload(ct, UploadRequest{Target: directTarget, Name: req.Name, Size: *req.Size, SHA256: req.SHA256})
	if err != nil {
		UploadFailure(c, err)
		return
	}
	if plan.FileID != "" {
		uploadResult(c, plan.FileID, plan.Name, plan.Mode)
		return
	}
	controller.Success(c, plan)
}

func uploadBody(c *gin.Context) {
	name := c.Query("name")
	if !ValidName(name) || c.ContentType() != "application/octet-stream" {
		UploadFailure(c, ErrInvalidUpload)
		return
	}
	id, err := Upload(ctx.GetContext(c), name, c.Request.ContentLength, c.Query("sha256"), c.Request.Body)
	if err != nil {
		UploadFailure(c, err)
		return
	}
	uploadResult(c, id, name, "ordinary")
}

func uploadPartBody(c *gin.Context) {
	n, err := strconv.ParseInt(c.Query("part_number"), 10, 64)
	if err != nil || c.ContentType() != "application/octet-stream" {
		UploadFailure(c, ErrInvalidUpload)
		return
	}
	err = UploadPart(ctx.GetContext(c), directTarget, c.Query("task_id"), n, c.Request.Body)
	if err != nil {
		UploadFailure(c, err)
		return
	}
	controller.Success(c, gin.H{"part_number": n})
}

func progressOrComplete(c *gin.Context) {
	var req struct {
		TaskID string `json:"task_id"`
	}
	if controller.BindBody(c, &req) != nil || req.TaskID == "" {
		UploadFailure(c, ErrInvalidUpload)
		return
	}
	ct := ctx.GetContext(c)
	plan, err := UploadProgress(ct, directTarget, req.TaskID)
	if err != nil {
		UploadFailure(c, err)
		return
	}
	if c.FullPath() == "/file/upload/progress" {
		controller.Success(c, plan)
		return
	}
	id, err := CompleteUpload(ct, directTarget, req.TaskID)
	if err != nil {
		UploadFailure(c, err)
		return
	}
	uploadResult(c, id, plan.Name, "completed")
}

func uploadResult(c *gin.Context, id, name, mode string) {
	var f File
	if err := ctx.GetContext(c).GetAppGorm().WithContext(c.Request.Context()).Where("id = ?", id).Take(&f).Error; err != nil {
		UploadFailure(c, err)
		return
	}
	controller.Success(c, gin.H{"mode": mode, "file_id": id, "name": name, "size": f.Size, "sha256": f.SHA256, "mime_type": f.MimeType, "extension": strings.ToLower(path.Ext(name))})
}
