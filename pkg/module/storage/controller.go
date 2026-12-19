package storage

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/davycun/eta/pkg/common/caller"
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/core/controller"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/module/app"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/davycun/eta/pkg/module/user"
	"github.com/gin-gonic/gin"
)

var (
	downloadRoutePath = "download"
	uploadRoutePath   = "upload"
	publicContextKey  = "eta_storage_public_visit"
	anonymityUserId   = "10000"
	anonymityAppId    = "10001"
	anonymityUser     = user.User{BaseEntity: entity.BaseEntity{ID: anonymityUserId}}
	anonymityApp      = app.App{BaseEntity: entity.BaseEntity{ID: anonymityAppId}}
)

type Controller struct {
	controller.DefaultController
}

func (handler *Controller) PublicPreSignDownload(c *gin.Context) {
	var (
		err   error
		ct    = ctx.GetContext(c)
		bc, _ = setting.GetStorageConfig(ct.GetAppGorm())
	)

	err = caller.NewCaller().
		Call(func(cl *caller.Caller) error {
			if bc.PublicFolder == "" {
				return errs.NewClientError("未配置公共目录，请检查 setting 配置")
			}
			return nil
		}).
		Call(func(cl *caller.Caller) error {
			ct, err = user.NewContext(anonymityUser, anonymityApp, "")
			if err != nil {
				return errs.NewClientError("初始化 context 失败")
			}
			ctx.BindGinContext(ct, c)
			ct.Set(publicContextKey, true)
			return nil
		}).Err
	if err != nil {
		handler.ProcessResult(c, nil, err)
		return
	}

	handler.preSign(c, ct, storage.Download)
}

func (handler *Controller) PreSignDownload(c *gin.Context) {
	handler.preSign(c, nil, storage.Download)
}

func (handler *Controller) PreSignUpload(c *gin.Context) {
	handler.preSign(c, nil, storage.Upload)
}

func (handler *Controller) DownloadFile(c *gin.Context) {
	var (
		filePath = c.Param("filepath")
		err      error
		aId, uId string
	)

	err = caller.NewCaller().
		Call(func(cl *caller.Caller) error {
			aId, uId, err = storage.VerifyLocalPreSignedParam(c, filePath)
			return err
		}).
		Call(func(cl *caller.Caller) error {
			return initAppUserContext(c, aId, uId)
		}).Err

	if err != nil {
		handler.ProcessResult(c, nil, err)
		return
	}

	if filePath == "" || filePath == storage.SEP {
		controller.Fail(c, 404, "文件路径不能为空", nil)
		return
	}
	bc, _ := setting.GetStorageConfig(ctx.GetContext(c).GetAppGorm())
	if bc.Platform != "local" || bc.RootFolder == "" {
		handler.ProcessResult(c, nil, errors.New("app not found or storage local config error"))
		return
	}

	filePath = strings.TrimPrefix(filePath, storage.SEP)
	serveLocal(c, bc.RootFolder, filePath)
}

func serveLocal(c *gin.Context, root, key string) {
	if !fs.ValidPath(key) || strings.Contains(key, "\\") {
		controller.Fail(c, 404, "文件路径不合法", nil)
		return
	}
	file, err := os.OpenInRoot(root, key)
	if err != nil {
		controller.Fail(c, 404, "文件不存在", nil)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		controller.Fail(c, 404, "只能下载文件", nil)
		return
	}
	http.ServeContent(c.Writer, c.Request, info.Name(), info.ModTime(), file)
}

func (handler *Controller) UploadFile(c *gin.Context) {
	var (
		filePath = c.Param("filepath")
		err      error
		aId, uId string
	)

	err = caller.NewCaller().
		Call(func(cl *caller.Caller) error {
			aId, uId, err = storage.VerifyLocalPreSignedParam(c, filePath)
			return err
		}).
		Call(func(cl *caller.Caller) error {
			return initAppUserContext(c, aId, uId)
		}).Err

	if err != nil {
		handler.ProcessResult(c, nil, err)
		return
	}

	bc, _ := setting.GetStorageConfig(ctx.GetContext(c).GetAppGorm())
	if bc.Platform != "local" || bc.RootFolder == "" {
		handler.ProcessResult(c, nil, errors.New("app not found or storage local config error"))
		return
	}

	const maxSize = 200 << 20
	key := strings.TrimPrefix(filePath, storage.SEP)
	if !allowedFile(key, bc.AllowFiletype) {
		controller.Fail(c, 400, "文件类型不合法", nil)
		return
	}
	if c.Request.ContentLength > maxSize {
		controller.Fail(c, 400, "文件太大了", nil)
		return
	}
	body := http.MaxBytesReader(c.Writer, c.Request.Body, maxSize)
	defer body.Close()
	svc := storage.NewStorageSvc(ctx.GetContext(c), bc.Storage)
	err = svc.PutLocalStream(key, body, c.Request.ContentLength)
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		controller.Fail(c, 400, "文件太大了", nil)
		return
	}
	if err != nil {
		handler.ProcessResult(c, nil, err)
		return
	}

	controller.Success(c, nil)
}

func (handler *Controller) ListObjects(c *gin.Context) {
	var (
		ct     = ctx.GetContext(c)
		cfg, _ = setting.GetStorageConfig(ct.GetAppGorm())
	)
	if cfg.Platform == "" {
		handler.ProcessResult(c, nil, errors.New("app not found or storage local config error"))
		return
	}

	prefix := c.Query("prefix")
	svc := storage.NewStorageSvc(ctx.GetContext(c), cfg.Storage)
	res, err := svc.ListObjects(prefix)
	handler.ProcessResult(c, res, err)
}
func (handler *Controller) DeleteObjects(c *gin.Context) {
	var (
		param storage.DeleteObjectsParam
		ct    = ctx.GetContext(c)
		appDb = ct.GetAppGorm()
		//bc          = setting.GetBackendConfig(ct.GetAppGorm())
		bc, _ = setting.GetStorageConfig(appDb)
	)
	if bc.Platform == "" {
		handler.ProcessResult(c, nil, errors.New("app not found or storage config err"))
		return
	}
	err := controller.BindBody(c, &param)
	if err != nil {
		handler.ProcessResult(c, nil, err)
		return
	}

	svc := storage.NewStorageSvc(ctx.GetContext(c), bc.Storage)
	res, err := svc.DeleteObjects(&param)
	handler.ProcessResult(c, res, err)
}

func (handler *Controller) preSign(c *gin.Context, ct *ctx.Context, preSignedType string) {
	if ct == nil {
		ct = ctx.GetContext(c)
	}
	var (
		err    error
		param  []storage.PreSignedParam
		result []storage.PreSignedResult
		svc    *storage.StoreSvc
		bc, _  = setting.GetStorageConfig(ct.GetAppGorm())
	)

	err = caller.NewCaller().
		Call(func(cl *caller.Caller) error {
			if bc.Platform == "" {
				return errs.NewClientError("ap not found or no storage config")
			}
			return nil
		}).
		Call(func(cl *caller.Caller) error {
			svc = storage.NewStorageSvc(ct, bc.Storage)
			// 下载单个文件，支持GET
			var p storage.PreSignedParam
			if ct.GetBool(publicContextKey) && preSignedType == storage.Download {
				er := controller.BindQuery(c, &p)
				if er == nil && p.FileName != "" {
					param = append(param, p)
				}
			}
			if len(param) <= 0 {
				return controller.BindBody(c, &param)
			}
			return nil
		}).
		Call(func(cl *caller.Caller) error {
			return preparePreSign(bc, ct.GetBool(publicContextKey), param)
		}).
		Call(func(cl *caller.Caller) error {
			result = make([]storage.PreSignedResult, len(param))
			return svc.BatchPreSignedUrl(preSignedType, &param, &result)
		}).Err

	if err == nil && preSignedType == storage.Download && len(param) == 1 && param[0].Redirect {
		c.Redirect(http.StatusFound, result[0].PreSignedUrl)
	} else {
		handler.ProcessResult(c, &result, err)
	}
}

func allowedFile(key, allowed string) bool {
	if key == "" || !fs.ValidPath(key) || strings.Contains(key, "\\") {
		return false
	}
	if allowed == "" {
		return true
	}
	for _, suffix := range strings.Split(allowed, ",") {
		if suffix != "" && strings.HasSuffix(key, suffix) {
			return true
		}
	}
	return false
}

func preparePreSign(cfg setting.StorageConfig, public bool, params []storage.PreSignedParam) error {
	const maxBatchSize = 100
	if len(params) > maxBatchSize {
		return fmt.Errorf("批量大小不能超过 %d", maxBatchSize)
	}
	for i := range params {
		p := &params[i]
		if public {
			folder := strings.Trim(cfg.PublicFolder, storage.SEP)
			if folder == "" {
				return errors.New("未配置公共目录")
			}
			p.FileName = folder + storage.SEP + strings.Trim(p.FileName, storage.SEP)
		} else {
			p.FileName = strings.TrimPrefix(p.FileName, storage.SEP)
		}
		if !strings.Contains(p.FileName, storage.SEP) {
			return errors.New("文件名需要包含表名")
		}
		if !allowedFile(p.FileName, cfg.AllowFiletype) {
			return errors.New("文件路径或类型不合法")
		}
		if p.Expires == 0 {
			p.Expires = 900
		}
	}
	return nil
}

func initAppUserContext(c *gin.Context, appId, userId string) (err error) {
	var (
		us user.User
		ap app.App
		ct = ctx.GetContext(c)
	)
	err = caller.NewCaller().
		Call(func(cl *caller.Caller) error {
			if userId == anonymityUserId {
				us = anonymityUser
			} else {
				us, err = user.LoadUserById(global.GetLocalGorm(), userId)
			}
			return err
		}).
		Call(func(cl *caller.Caller) error {
			if appId == anonymityAppId {
				ap = anonymityApp
			} else {
				ap, err = app.LoadAppById(global.GetLocalGorm(), appId)
			}
			return err
		}).
		Call(func(cl *caller.Caller) error {
			if us.ID != "" && ap.ID != "" {
				ct, err = user.NewContext(us, ap, "")
			} else {
				return errs.NewServerError("用户或应用不存在")
			}
			return err
		}).
		Call(func(cl *caller.Caller) error {
			ctx.BindGinContext(ct, c)
			ct.Set(publicContextKey, true)
			return nil
		}).Err

	return err
}
