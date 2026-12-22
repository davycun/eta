package storage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestStorageLocalStream(t *testing.T) {
	root := t.TempDir()
	d := localDriver{root}
	ctx := t.Context()
	const key = "files/a.bin"
	const size = 16 << 20
	require.NoError(t, d.Put(ctx, key, io.LimitReader(zeroSource{}, size), size))
	info, err := d.Stat(ctx, key)
	require.NoError(t, err)
	require.EqualValues(t, size, info.Size)
	for _, data := range []string{"a", "abc"} {
		require.ErrorIs(t, d.Put(ctx, key, strings.NewReader(data), 2), ErrSizeMismatch)
	}
	body, err := d.Open(ctx, key)
	require.NoError(t, err)
	n, err := io.Copy(io.Discard, body)
	require.NoError(t, err)
	require.NoError(t, body.Close())
	require.EqualValues(t, size, n)
	entries, err := os.ReadDir(filepath.Join(root, "files"))
	require.NoError(t, err)
	require.Len(t, entries, 1)
	cancelCtx, cancel := context.WithCancel(ctx)
	body, err = d.Open(cancelCtx, key)
	require.NoError(t, err)
	cancel()
	_, err = body.Read(make([]byte, 1))
	require.ErrorIs(t, err, context.Canceled)
	require.NoError(t, body.Close())
	require.ErrorIs(t, d.Put(cancelCtx, key, strings.NewReader(""), 0), context.Canceled)
	require.NoError(t, d.Delete(ctx, key))
	_, err = d.Stat(ctx, key)
	require.ErrorIs(t, err, fs.ErrNotExist)
	require.NoError(t, d.Put(ctx, "empty", bytes.NewReader(nil), 0))
}

type zeroSource struct{}

func (zeroSource) Read(p []byte) (int, error) { clear(p); return len(p), nil }

func TestStorageLocalBoundary(t *testing.T) {
	root := t.TempDir()
	d := localDriver{root}
	outside := t.TempDir()
	require.NoError(t, os.Symlink(outside, filepath.Join(root, "link")))
	for _, key := range []string{"", "/absolute", "../outside", "nested/../outside", "link/file", "a\\b"} {
		require.Error(t, d.Put(t.Context(), key, strings.NewReader("a"), 1))
		_, err := d.Open(t.Context(), key)
		require.Error(t, err)
		require.Error(t, d.Delete(t.Context(), key))
	}
	files, err := os.ReadDir(outside)
	require.NoError(t, err)
	require.Empty(t, files)
}

func TestStorageS3Stream(t *testing.T) {
	const data = "test file"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bucket/base/docs/a.txt" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.Header().Set("Last-Modified", time.Now().UTC().Format(http.TimeFormat))
		switch r.Method {
		case http.MethodPut:
			b, err := io.ReadAll(r.Body)
			if err != nil || string(b) != data {
				t.Errorf("invalid body or read error: %v", err)
			}
		case http.MethodHead:
			w.Header().Set("Content-Length", fmt.Sprint(len(data)))
			w.Header().Set("Content-Type", "text/plain")
		case http.MethodGet:
			io.WriteString(w, data)
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	defer srv.Close()
	t.Setenv("ETA_STORAGE_TEST_ACCESS", "example")
	t.Setenv("ETA_STORAGE_TEST_SECRET", "example")
	cfg := Instance{Driver: "s3", Config: json.RawMessage(fmt.Sprintf(`{"platform":"minio","bucket":"bucket","region":"us-east-1","endpoint":%q,"root_folder":"/base/","access_key_env":"ETA_STORAGE_TEST_ACCESS","secret_key_env":"ETA_STORAGE_TEST_SECRET"}`, srv.URL))}
	driver, err := cfg.NewDriver()
	require.NoError(t, err)
	ctx := t.Context()
	key := "docs/a.txt"
	for _, r := range []io.Reader{strings.NewReader(data), bytes.NewBufferString(data)} {
		require.NoError(t, driver.Put(ctx, key, r, int64(len(data))))
	}
	info, err := driver.Stat(ctx, key)
	require.NoError(t, err)
	require.EqualValues(t, len(data), info.Size)
	body, err := driver.Open(ctx, key)
	require.NoError(t, err)
	b, err := io.ReadAll(body)
	require.NoError(t, err)
	require.NoError(t, body.Close())
	require.Equal(t, data, string(b))
	signed, err := driver.(ReadPresigner).PresignRead(ctx, key, time.Minute)
	require.NoError(t, err)
	u, err := url.Parse(signed)
	require.NoError(t, err)
	require.Equal(t, "/bucket/base/docs/a.txt", u.Path)
	require.Equal(t, "60", u.Query().Get("X-Amz-Expires"))
	require.NoError(t, driver.Delete(ctx, key))
}

func TestStorageOSSPresign(t *testing.T) {
	instance, err := LegacyInstance(Storage{Platform: StorePlatformAliYunOss, Endpoint: "https://oss-cn-hangzhou.example.test", Region: "cn-hangzhou", Https: true, AccessKey: "example", SecretKey: "example", Bucket: "test-bucket", RootFolder: "base"})
	require.NoError(t, err)
	driver, err := instance.NewDriver()
	require.NoError(t, err)
	raw, err := driver.(ReadPresigner).PresignRead(t.Context(), "a.txt", time.Minute)
	require.NoError(t, err)
	u, err := url.Parse(raw)
	require.NoError(t, err)
	require.Equal(t, "test-bucket.oss-cn-hangzhou.example.test", u.Host)
	require.Equal(t, "/base/a.txt", u.Path)
	require.NotEmpty(t, u.Query().Get("x-oss-signature"))
	require.Empty(t, u.Query().Get("X-Amz-Signature"))
}

func BenchmarkStorageLocalStream(b *testing.B) {
	for _, size := range []int64{1 << 20, 32 << 20} {
		b.Run(fmt.Sprintf("%dMiB", size>>20), func(b *testing.B) {
			d := localDriver{b.TempDir()}
			b.SetBytes(size)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := d.Put(b.Context(), "large.bin", io.LimitReader(zeroSource{}, size), size); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestStorageMissingCredentials(t *testing.T) {
	t.Setenv("ETA_STORAGE_MISSING", "")
	cfg := Instance{Driver: "s3", Config: json.RawMessage(`{"bucket":"example","endpoint":"https://storage.example.test","accessKey":"example","secretKey":"fallback","secret_key_env":"ETA_STORAGE_MISSING"}`)}
	_, err := cfg.NewDriver()
	require.ErrorIs(t, err, ErrInvalidConfig)
	require.NotContains(t, err.Error(), "fallback")
}
