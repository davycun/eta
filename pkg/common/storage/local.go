package storage

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"mime"
	"os"
	"path/filepath"
)

type localDriver struct{ root string }

func localFactory(raw json.RawMessage) (Driver, error) {
	var s Storage
	if err := json.Unmarshal(raw, &s); err != nil || s.RootFolder == "" {
		return nil, ErrInvalidConfig
	}
	return localDriver{s.RootFolder}, nil
}

func (d localDriver) openRoot(ctx context.Context, key string, create bool) (*os.Root, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !validKey(key) || !filepath.IsLocal(key) {
		return nil, ErrInvalidKey
	}
	if create {
		if err := os.MkdirAll(d.root, 0750); err != nil {
			return nil, err
		}
	}
	return os.OpenRoot(d.root)
}

func (d localDriver) Put(ctx context.Context, key string, reader io.Reader, size int64) error {
	if size < 0 {
		return ErrSizeMismatch
	}
	return d.write(ctx, key, reader, size)
}

// PutLocalStream accepts a bounded reader from the legacy HTTP upload route.
// A size of -1 means a chunked request with no Content-Length.
func (s *StoreSvc) PutLocalStream(key string, reader io.Reader, size int64) error {
	if s.storage.Platform != StorePlatformLocal || s.storage.RootFolder == "" {
		return ErrInvalidConfig
	}
	return (localDriver{s.storage.RootFolder}).write(s.requestContext(), key, reader, size)
}

func (d localDriver) write(ctx context.Context, key string, reader io.Reader, size int64) error {
	root, err := d.openRoot(ctx, key, true)
	if err != nil {
		return err
	}
	defer root.Close()
	dir := filepath.Dir(key)
	if err = root.MkdirAll(dir, 0750); err != nil {
		return err
	}
	// Publish only complete writes, including when overwriting an existing key.
	tmp := filepath.Join(dir, ".eta-"+rand.Text())
	file, err := root.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer root.Remove(tmp)
	if size == -1 {
		_, err = io.Copy(file, contextReader{ctx, reader})
	} else {
		err = copySized(ctx, file, reader, size)
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return root.Rename(tmp, key)
}

func (d localDriver) openFile(ctx context.Context, key string) (*os.File, error) {
	root, err := d.openRoot(ctx, key, false)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	info, err := root.Stat(key)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrInvalidKey
	}
	return root.Open(key)
}

func (d localDriver) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	file, err := d.openFile(ctx, key)
	if err != nil {
		return nil, err
	}
	return struct {
		io.Reader
		io.Seeker
		io.Closer
	}{contextReader{ctx, file}, file, file}, nil
}

func (d localDriver) Stat(ctx context.Context, key string) (*ObjectInfo, error) {
	file, err := d.openFile(ctx, key)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	return &ObjectInfo{Size: info.Size(), ContentType: mime.TypeByExtension(filepath.Ext(key))}, nil
}

func (d localDriver) Delete(ctx context.Context, key string) error {
	root, err := d.openRoot(ctx, key, false)
	if err != nil {
		return err
	}
	defer root.Close()
	info, err := root.Lstat(key)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return ErrInvalidKey
	}
	return root.Remove(key)
}
