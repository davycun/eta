package storage

import (
	"context"
	"encoding/json"
	"io"
	"net/url"
	"os"
	"strings"
	"time"
)

type remote interface {
	put(context.Context, string, io.Reader, int64) error
	open(context.Context, string) (io.ReadCloser, error)
	stat(context.Context, string) (*ObjectInfo, error)
	remove(context.Context, string) error
	sign(context.Context, string, time.Duration, bool, string) (string, error)
	list(context.Context, string) ([]ListObjectsResult, error)
}
type remoteDriver struct {
	remote
	prefix string
}

func remoteFactory(platform string) Factory {
	return func(raw json.RawMessage) (Driver, error) {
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
		if platform != "" {
			if cfg.Platform != "" && cfg.Platform != platform {
				return nil, ErrInvalidConfig
			}
			cfg.Platform = platform
		}
		client, err := newRemote(cfg.Storage)
		if err != nil {
			return nil, err
		}
		return &remoteDriver{client, prefix}, nil
	}
}
func newRemote(cfg Storage) (remote, error) {
	if cfg.AccessKey == "" || cfg.SecretKey == "" || cfg.Bucket == "" || cfg.Endpoint == "" {
		return nil, ErrInvalidConfig
	}
	if !strings.Contains(cfg.Endpoint, "://") {
		scheme := "http://"
		if cfg.Https || cfg.Platform == StorePlatformAliYunOss {
			scheme = "https://"
		}
		cfg.Endpoint = scheme + cfg.Endpoint
	}
	u, err := url.Parse(cfg.Endpoint)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || strings.Trim(u.Path, "/") != "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, ErrInvalidConfig
	}
	switch cfg.Platform {
	case StorePlatformMinio, "":
		return newMinio(cfg, u)
	case StorePlatformAliYunOss:
		return newOSS(cfg, u)
	default:
		return nil, ErrInvalidConfig
	}
}

// The SDK may rewind the body for signing or retries. Only non-seekable
// streams need a temporary file. Never buffer an entire object in memory.
func (d *remoteDriver) Put(ctx context.Context, key string, r io.Reader, size int64) error {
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
		tmp, err := os.CreateTemp("", "eta-storage-*")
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
	return d.put(ctx, d.prefix+key, r, size)
}
func (d *remoteDriver) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if !validKey(key) {
		return nil, ErrInvalidKey
	}
	return d.open(ctx, d.prefix+key)
}
func (d *remoteDriver) Stat(ctx context.Context, key string) (*ObjectInfo, error) {
	if !validKey(key) {
		return nil, ErrInvalidKey
	}
	return d.stat(ctx, d.prefix+key)
}
func (d *remoteDriver) Delete(ctx context.Context, key string) error {
	if !validKey(key) {
		return ErrInvalidKey
	}
	return d.remove(ctx, d.prefix+key)
}
func (d *remoteDriver) PresignRead(ctx context.Context, key string, ttl time.Duration) (string, error) {
	if !validKey(key) {
		return "", ErrInvalidKey
	}
	if ttl < time.Second {
		return "", ErrInvalidConfig
	}
	return d.sign(ctx, d.prefix+key, ttl, false, "")
}
