package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type s3Driver struct {
	client *s3.Client
	bucket string
	prefix string
}

func s3Factory(raw json.RawMessage) (Driver, error) {
	var cfg struct {
		Storage
		AccessKeyEnv string `json:"access_key_env"`
		SecretKeyEnv string `json:"secret_key_env"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, ErrInvalidConfig
	}
	for _, name := range []string{cfg.AccessKeyEnv, cfg.SecretKeyEnv} {
		if name != "" && !strings.HasPrefix(name, "ETA_STORAGE_") {
			return nil, ErrInvalidConfig
		}
	}
	if cfg.AccessKeyEnv != "" {
		cfg.AccessKey = os.Getenv(cfg.AccessKeyEnv)
	}
	if cfg.SecretKeyEnv != "" {
		cfg.SecretKey = os.Getenv(cfg.SecretKeyEnv)
	}
	if cfg.AccessKey == "" || cfg.SecretKey == "" || cfg.Endpoint == "" || cfg.Bucket == "" {
		return nil, ErrInvalidConfig
	}
	prefix := strings.Trim(cfg.RootFolder, "/")
	if prefix != "" {
		if !validKey(prefix) {
			return nil, ErrInvalidKey
		}
		prefix += "/"
	}
	client, err := S3Client(cfg.Platform, cfg.AccessKey, cfg.SecretKey, cfg.Endpoint, cfg.Region, cfg.Https)
	if err != nil {
		return nil, err
	}
	return &s3Driver{client: client, bucket: cfg.Bucket, prefix: prefix}, nil
}

// The SDK may rewind the body for signing or retries. Only non-seekable
// streams need a temporary file. Never buffer an entire object in memory.
func (d *s3Driver) Put(ctx context.Context, key string, r io.Reader, size int64) error {
	if !validKey(key) {
		return ErrInvalidKey
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if size < 0 {
		return ErrSizeMismatch
	}
	if body, ok := r.(io.ReadSeeker); ok {
		start, err := body.Seek(0, io.SeekCurrent)
		if err != nil {
			return err
		}
		end, err := body.Seek(0, io.SeekEnd)
		if err != nil {
			return err
		}
		if _, err = body.Seek(start, io.SeekStart); err != nil {
			return err
		}
		if end-start != size {
			return ErrSizeMismatch
		}
	} else {
		tmp, err := os.CreateTemp("", "eta-s3-*")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		defer tmp.Close()
		if err = copySized(ctx, tmp, r, size); err != nil {
			return err
		}
		if _, err = tmp.Seek(0, io.SeekStart); err != nil {
			return err
		}
		r = tmp
	}
	_, err := d.client.PutObject(ctx, &s3.PutObjectInput{Bucket: &d.bucket, Key: aws.String(d.prefix + key), Body: r, ContentLength: &size})
	return err
}

func objectError(err error) error {
	var missing *types.NoSuchKey
	var notFound *types.NotFound
	if errors.As(err, &missing) || errors.As(err, &notFound) {
		return fmt.Errorf("%w: %w", fs.ErrNotExist, err)
	}
	return err
}

func (d *s3Driver) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if !validKey(key) {
		return nil, ErrInvalidKey
	}
	obj, err := d.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &d.bucket, Key: aws.String(d.prefix + key)})
	if err != nil {
		return nil, objectError(err)
	}
	return obj.Body, nil
}

func (d *s3Driver) Stat(ctx context.Context, key string) (*ObjectInfo, error) {
	if !validKey(key) {
		return nil, ErrInvalidKey
	}
	obj, err := d.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: &d.bucket, Key: aws.String(d.prefix + key)})
	if err != nil {
		return nil, objectError(err)
	}
	return &ObjectInfo{Size: aws.ToInt64(obj.ContentLength), ContentType: aws.ToString(obj.ContentType)}, nil
}

func (d *s3Driver) Delete(ctx context.Context, key string) error {
	if !validKey(key) {
		return ErrInvalidKey
	}
	_, err := d.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &d.bucket, Key: aws.String(d.prefix + key)})
	return objectError(err)
}

func (d *s3Driver) PresignRead(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if !validKey(key) {
		return "", ErrInvalidKey
	}
	if ttl < time.Second {
		return "", ErrInvalidConfig
	}
	req, err := s3.NewPresignClient(d.client).PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: &d.bucket, Key: aws.String(d.prefix + key),
	}, func(o *s3.PresignOptions) { o.Expires = ttl })
	if err != nil {
		return "", err
	}
	return req.URL, nil
}
