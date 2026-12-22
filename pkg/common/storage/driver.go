package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
	"sync"
	"time"
)

// Driver operates on keys relative to a configured storage instance.
// Put consumes a stream of the declared size. Callers close streams returned by Open.
type Driver interface {
	Put(ctx context.Context, key string, reader io.Reader, size int64) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	Stat(ctx context.Context, key string) (*ObjectInfo, error)
}

type ObjectInfo struct {
	Size        int64
	ContentType string
}

// ReadPresigner is optional. Local files are served through File only.
type ReadPresigner interface {
	PresignRead(context.Context, string, time.Duration) (string, error)
}

type Factory func(json.RawMessage) (Driver, error)

type Instance struct {
	Driver string          `json:"driver"`
	Config json.RawMessage `json:"config"`
}

var (
	ErrInvalidConfig = errors.New("invalid storage configuration")
	ErrInvalidKey    = errors.New("invalid storage object key")
	ErrSizeMismatch  = errors.New("storage object size mismatch")
	factories        = map[string]Factory{"local": localFactory, "s3": remoteFactory(""), StorePlatformMinio: remoteFactory(StorePlatformMinio), StorePlatformAliYunOss: remoteFactory(StorePlatformAliYunOss)}
	registryMu       sync.RWMutex
)

// Register installs a process-wide factory. Instance configuration is scoped to the caller.
func Register(name string, factory Factory) error {
	if strings.TrimSpace(name) == "" || factory == nil {
		return ErrInvalidConfig
	}
	registryMu.Lock()
	defer registryMu.Unlock()
	if _, exists := factories[name]; exists {
		return fmt.Errorf("%w: duplicate driver %q", ErrInvalidConfig, name)
	}
	factories[name] = factory
	return nil
}

func (i Instance) NewDriver() (Driver, error) {
	registryMu.RLock()
	factory := factories[i.Driver]
	registryMu.RUnlock()
	if factory == nil {
		return nil, fmt.Errorf("%w: unknown driver %q", ErrInvalidConfig, i.Driver)
	}
	driver, err := factory(i.Config)
	if err != nil || driver == nil {
		// Third-party errors can contain the raw configuration or credentials.
		return nil, fmt.Errorf("%w: cannot initialize driver %q", ErrInvalidConfig, i.Driver)
	}
	return driver, nil
}

// LegacyInstance adapts a single-platform configuration without changing its JSON shape.
func LegacyInstance(s Storage) (Instance, error) {
	var name string
	switch s.Platform {
	case StorePlatformLocal:
		name = "local"
	case StorePlatformMinio, StorePlatformAliYunOss:
		name = s.Platform
	default:
		return Instance{}, ErrInvalidConfig
	}
	raw, err := json.Marshal(s)
	return Instance{Driver: name, Config: raw}, err
}

func validKey(key string) bool {
	return key != "." && fs.ValidPath(key) && !strings.ContainsAny(key, "\\\x00")
}

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

func copySized(ctx context.Context, dst io.Writer, src io.Reader, size int64) error {
	if size < 0 {
		return ErrSizeMismatch
	}
	r := contextReader{ctx, src}
	n, err := io.Copy(dst, io.LimitReader(r, size))
	if err != nil {
		return err
	}
	if n != size {
		return ErrSizeMismatch
	}
	var extra [1]byte
	_, err = io.ReadFull(r, extra[:])
	if err == io.EOF {
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	return ErrSizeMismatch
}
