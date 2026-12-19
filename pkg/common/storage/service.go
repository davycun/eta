package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/utils"
	"github.com/duke-git/lancet/v2/slice"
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
		accessKey   = storage.AccessKey
		secretKey   = storage.SecretKey
		endpoint    = storage.Endpoint
		region      = storage.Region
		bucket      = storage.Bucket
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
	var presigner S3Presigner
	if platform != "local" {
		s3client, err := S3Client(platform, accessKey, secretKey, endpoint, region, https)
		if err != nil {
			return err
		}
		presignClient := s3.NewPresignClient(s3client)
		presigner = S3Presigner{PresignClient: presignClient}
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
		presignedGetRequest, _err := presigner.GetObject(bucket, objKey, param.Expires)
		if _err != nil {
			return _err
		}
		result.PreSignedUrl = presignedGetRequest.URL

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
		presignedPutRequest, _err := presigner.PutObject(bucket, objKey, param.Expires, contentType)
		if _err != nil {
			return _err
		}
		result.PreSignedUrl = presignedPutRequest.URL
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
	var (
		storage    = s.storage
		platform   = storage.Platform
		accessKey  = storage.AccessKey
		secretKey  = storage.SecretKey
		endpoint   = storage.Endpoint
		region     = storage.Region
		bucket     = storage.Bucket
		https      = storage.Https
		rootFolder = storage.RootFolder
		delimiter  = SEP
	)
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
		rootFolder = strings.TrimPrefix(rootFolder, SEP)
		s3client, err1 := S3Client(platform, accessKey, secretKey, endpoint, region, https)
		if err1 != nil {
			return &result, err1
		}
		prefix = filepath.Join(rootFolder, prefix) + SEP
		input := &s3.ListObjectsV2Input{
			Bucket:            &bucket,
			ContinuationToken: nil,
			Delimiter:         &delimiter,
			Prefix:            &prefix,
			RequestPayer:      "",
			StartAfter:        nil,
		}
		for {
			resp, err2 := s3client.ListObjectsV2(s.requestContext(), input)
			if err2 != nil {
				return &result, err2
			}
			result = append(result, slice.Map(resp.CommonPrefixes, func(index int, item types.CommonPrefix) ListObjectsResult {
				n := strings.TrimSuffix(strings.TrimPrefix(*item.Prefix, prefix), SEP)
				return ListObjectsResult{Name: n, IsDir: true}
			})...)

			result = append(result, slice.Map(resp.Contents, func(index int, item types.Object) ListObjectsResult {
				n := strings.TrimPrefix(*item.Key, prefix)
				return ListObjectsResult{Name: n, IsDir: false, Size: ctype.NewIntPrt(*item.Size), LastModified: ctype.NewLocalTimePrt(*item.LastModified)}
			})...)

			if resp.IsTruncated == nil || !*resp.IsTruncated {
				break
			}
			input.ContinuationToken = resp.NextContinuationToken
		}

		return &result, nil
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
	var (
		storage    = s.storage
		platform   = storage.Platform
		accessKey  = storage.AccessKey
		secretKey  = storage.SecretKey
		endpoint   = storage.Endpoint
		region     = storage.Region
		bucket     = storage.Bucket
		https      = storage.Https
		rootFolder = strings.TrimPrefix(storage.RootFolder, SEP)
	)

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
		s3client, err1 := S3Client(platform, accessKey, secretKey, endpoint, region, https)
		if err1 != nil {
			return &result, err1
		}
		prefix := rootFolder + SEP
		input := &s3.DeleteObjectsInput{
			Bucket: &bucket,
			Delete: &types.Delete{
				Objects: slice.Map(param.Keys, func(index int, item string) types.ObjectIdentifier {
					objKey, _ := NewObjectKey(item, rootFolder, false)
					return types.ObjectIdentifier{Key: &objKey}
				})},
			BypassGovernanceRetention: nil,
			ChecksumAlgorithm:         "",
			ExpectedBucketOwner:       nil,
			MFA:                       nil,
			RequestPayer:              "",
		}
		resp, err2 := s3client.DeleteObjects(s.requestContext(), input)
		if err2 != nil {
			return &result, err2
		}
		for _, obj := range resp.Deleted {
			result = append(result, DeleteObjectsResult{Key: strings.TrimPrefix(*obj.Key, prefix), Deleted: true})
		}
		if len(resp.Errors) > 0 {
			return &result, errors.New(fmt.Sprintf("%s", strings.Join(slice.Map(resp.Errors, func(index int, item types.Error) string {
				return *item.Message
			}), "\n")))
		}

		return &result, nil
	default:
		return &result, errors.New("unknown platform")
	}

}
