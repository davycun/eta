package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/utils"
	"github.com/duke-git/lancet/v2/slice"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type StoreSvc struct {
	//service.DefaultService
	storage Storage
	c       *ctx.Context
}

func NewStorageSvc(c *ctx.Context, s Storage) *StoreSvc {
	svc := &StoreSvc{}
	svc.c = c
	svc.storage = s
	return svc
}

func (s *StoreSvc) BatchPreSignedUrl(preSignedType string, param *[]PreSignedParam, result *[]PreSignedResult) error {
	for i := 0; i < len(*param); i++ {
		err := s.PreSignedUrl(preSignedType, &(*param)[i], &(*result)[i])
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *StoreSvc) PreSignedUrl(preSignedType string, param *PreSignedParam, result *PreSignedResult) error {
	var (
		fileName    = strings.TrimPrefix(param.FileName, SEP)
		contentType = param.Headers["Content-Type"]
		storage     = s.storage
		platform    = storage.Platform
		endpoint    = storage.Endpoint
		https       = storage.Https
		forwardPath = storage.ForwardPath
		rootFolder  = strings.TrimPrefix(storage.RootFolder, SEP)
	)
	result.Platform = platform
	result.FileName = fileName

	if forwardPath != "" {
		// 主要是看minio经过nginx转发时用的是不是https
		endpoint = fmt.Sprintf("%s://%s", utils.HttpScheme(https), utils.RequestHost(s.c.GetGinContext()))
		//endpoint = fmt.Sprintf("%s://%s", endpointSchema, "zzlydj.wgly.hangzhou.gov.cn")
		if platform == "local" {
			endpoint = fmt.Sprintf("%s%s", endpoint, forwardPath)
		}
	}
	var presigner remote
	if platform != StorePlatformLocal {
		storage.Endpoint = endpoint
		var err error
		presigner, err = newRemote(storage)
		if err != nil {
			return err
		}
	}
	switch preSignedType {
	case Download: // 下载
		if platform == "local" {
			objKey, _ := NewObjectKey(fileName, "", false)
			result.FilePath = objKey
			rawUrl := strings.Join([]string{endpoint, "storage", downloadRoutePath, objKey}, SEP)
			uri, err := url.Parse(rawUrl)
			if err != nil {
				return err
			}
			host := s.c.GetGinContext().Request.Host
			uri.RawQuery = buildLocalPreSignedParam(
				host, objKey, param.Expires,
				s.c.GetContextAppId(),
				s.c.GetContextUserId(),
			).Encode()
			result.PreSignedUrl = uri.String()
			return nil
		}

		objKey, _ := NewObjectKey(fileName, rootFolder, false)
		result.FilePath = objKey
		signed, err := presigner.sign(s.requestContext(), objKey, time.Duration(param.Expires)*time.Second, false, contentType)
		if err != nil {
			return err
		}
		result.PreSignedUrl = signed

	case Upload: // 上传
		if platform == "local" {
			objKey, _ := NewObjectKey(fileName, "", !param.DisableAppendTime)
			result.FilePath = objKey
			rawUrl := strings.Join([]string{endpoint, "storage", uploadRoutePath, objKey}, SEP)
			uri, err := url.Parse(rawUrl)
			if err != nil {
				return err
			}
			host := s.c.GetGinContext().Request.Host
			uri.RawQuery = buildLocalPreSignedParam(
				host, objKey, param.Expires,
				s.c.GetContextAppId(),
				s.c.GetContextUserId(),
			).Encode()
			result.PreSignedUrl = uri.String()
			return nil
		}
		objKey, _ := NewObjectKey(fileName, rootFolder, !param.DisableAppendTime)
		result.FilePath = objKey
		signed, err := presigner.sign(s.requestContext(), objKey, time.Duration(param.Expires)*time.Second, true, contentType)
		if err != nil {
			return err
		}
		result.PreSignedUrl = signed
	}
	if forwardPath != "" {
		u, _err := url.Parse(result.PreSignedUrl)
		if _err != nil {
			return _err
		}
		u.Scheme = utils.Scheme(s.c.GetGinContext()) // 要换成请求进来时的scheme
		u.Path = fmt.Sprintf("%s%s", forwardPath, u.Path)
		result.PreSignedUrl = u.String()
	}
	return nil
}

// The legacy S3 API takes full keys, while local Gin wildcard paths
// include a leading slash. New drivers always take relative keys.
func (s *StoreSvc) legacyDriver(key string) (Driver, string, error) {
	cfg := s.storage
	if cfg.Platform == StorePlatformLocal {
		key = strings.TrimPrefix(key, SEP)
	} else {
		cfg.RootFolder = ""
	}
	instance, err := LegacyInstance(cfg)
	if err != nil {
		return nil, "", err
	}
	driver, err := instance.NewDriver()
	return driver, key, err
}

func (s *StoreSvc) requestContext() context.Context {
	if s.c != nil {
		if c := s.c.GetGinContext(); c != nil && c.Request != nil {
			return c.Request.Context()
		}
	}
	return context.Background()
}

func (s *StoreSvc) PutObject(objKey string, rawData []byte) error {
	driver, key, err := s.legacyDriver(objKey)
	if err != nil {
		return err
	}
	return driver.Put(s.requestContext(), key, bytes.NewReader(rawData), int64(len(rawData)))
}

func (s *StoreSvc) GetObject(objKey string) ([]byte, error) {
	driver, key, err := s.legacyDriver(objKey)
	if err != nil {
		return nil, err
	}
	body, err := driver.Open(s.requestContext(), key)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	return io.ReadAll(body)
}

func (s *StoreSvc) ListObjects(prefix string) (*[]ListObjectsResult, error) {
	result := make([]ListObjectsResult, 0)
	if s.c == nil || !s.c.GetContextIsManager() {
		return &result, errors.New("只有管理员才能列举文件")
	}
	rootFolder := s.storage.RootFolder
	platform := s.storage.Platform
	switch platform {
	case StorePlatformLocal:
		root, err := os.OpenRoot(rootFolder)
		if errors.Is(err, fs.ErrNotExist) {
			return &result, nil
		}
		if err != nil {
			return nil, err
		}
		defer root.Close()
		prefix = strings.Trim(prefix, SEP)
		if prefix == "" {
			prefix = "."
		}
		files, err := fs.ReadDir(root.FS(), prefix)
		if errors.Is(err, fs.ErrNotExist) {
			return &result, nil
		}
		if err != nil {
			return nil, err
		}
		result = append(result, slice.Map(files, func(index int, item os.DirEntry) ListObjectsResult {
			if item.IsDir() {
				return ListObjectsResult{Name: item.Name(), IsDir: true}
			} else {
				var (
					size *ctype.Integer
					mt   *ctype.LocalTime
				)
				info, err1 := item.Info()
				if err1 == nil {
					size = ctype.NewIntPrt(info.Size())
					mt = ctype.NewLocalTimePrt(info.ModTime())
				}
				return ListObjectsResult{Name: item.Name(), IsDir: false, Size: size, LastModified: mt}
			}
		})...)

		return &result, nil
	case StorePlatformMinio, StorePlatformAliYunOss:
		client, err := newRemote(s.storage)
		if err != nil {
			return nil, err
		}
		prefix = strings.Trim(filepath.Join(strings.Trim(rootFolder, SEP), prefix), SEP)
		if prefix != "" {
			prefix += SEP
		}
		result, err = client.list(s.requestContext(), prefix)
		return &result, err
	default:
		return &result, errors.New("unknown platform")
	}

}

func (s *StoreSvc) DeleteObjects(param *DeleteObjectsParam) (*[]DeleteObjectsResult, error) {
	result := make([]DeleteObjectsResult, 0)
	if s.c == nil || !s.c.GetContextIsManager() {
		return &result, errors.New("只有管理员才能删除文件")
	}
	if param == nil {
		return &result, nil
	}
	platform := s.storage.Platform
	switch platform {
	case StorePlatformLocal:
		var errs []error
		driver := localDriver{s.storage.RootFolder}
		for _, item := range param.Keys {
			key := strings.TrimPrefix(item, SEP)
			err := driver.Delete(s.requestContext(), key)
			result = append(result, DeleteObjectsResult{Key: strings.TrimPrefix(filepath.Join(s.storage.RootFolder, key), s.storage.RootFolder), Deleted: err == nil})
			if err != nil {
				errs = append(errs, err)
			}
		}
		return &result, errors.Join(errs...)
	case "minio", "aliyun_oss":
		instance, err := LegacyInstance(s.storage)
		if err != nil {
			return nil, err
		}
		driver, err := instance.NewDriver()
		if err != nil {
			return nil, err
		}
		var errs []error
		for _, item := range param.Keys {
			key := strings.TrimPrefix(item, SEP)
			e := driver.Delete(s.requestContext(), key)
			if e != nil {
				errs = append(errs, e)
			}
			result = append(result, DeleteObjectsResult{Key: key, Deleted: e == nil})
		}
		return &result, errors.Join(errs...)
	default:
		return &result, errors.New("unknown platform")
	}

}
