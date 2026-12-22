package file_test

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/stretchr/testify/require"
)

// Avoid printing SDK errors, which can include credentials and signed URLs.
func checkLive(t *testing.T, step string, err error) {
	t.Helper()
	if err == nil {
		return
	}
	var ossErr *oss.ServiceError
	if errors.As(err, &ossErr) {
		t.Fatalf("%s: %s", step, ossErr.Code)
	}
	var api interface{ ErrorCode() string }
	if errors.As(err, &api) {
		t.Fatalf("%s: %s", step, api.ErrorCode())
	}
	t.Fatalf("%s: %T", step, err)
}

func TestStorageLive(t *testing.T) {
	if os.Getenv("ETA_STORAGE_LIVE") != "yes" {
		t.Skip("opt in with ETA_STORAGE_LIVE=yes")
	}
	for _, provider := range []string{"MINIO", "OSS"} {
		t.Run(provider, func(t *testing.T) {
			get := func(k string) string {
				name := provider + "_" + k
				v := os.Getenv(name)
				if v == "" {
					t.Fatalf("missing %s", name)
				}
				return v
			}
			endpoint := get("ENDPOINT")
			if !strings.Contains(endpoint, "://") {
				endpoint = "https://" + endpoint
			}
			u, err := url.Parse(endpoint)
			checkLive(t, "endpoint", err)
			platform, region := storage.StorePlatformMinio, "us-east-1"
			if provider == "OSS" {
				platform = storage.StorePlatformAliYunOss
				region = strings.TrimPrefix(strings.Split(u.Hostname(), ".")[0], "oss-")
				require.Equal(t, "https", u.Scheme)
			}
			if v := os.Getenv(provider + "_REGION"); v != "" {
				region = v
			}
			prefix := "eta-live/" + rand.Text()
			instance, err := storage.LegacyInstance(storage.Storage{Platform: platform, Region: region, Endpoint: endpoint, Https: u.Scheme == "https", Bucket: get("BUCKET_NAME"), AccessKey: get("ACCESS_KEY"), SecretKey: get("SECRET_KEY"), RootFolder: prefix})
			checkLive(t, "instance", err)
			driver, err := instance.NewDriver()
			checkLive(t, "driver", err)
			c, _ := setup(t)
			cfg := setting.GetDefault[setting.StorageConfig](setting.ConfigStorageCategory, setting.ConfigStorageName)
			cfg.Instances = map[string]storage.Instance{cfg.DefaultCode: instance}
			setting.AddDefaultStorageConfig(cfg)
			setConfig(file.Config{})
			body := rand.Text() + "-联调"
			id, err := file.Upload(c, "sample.txt", int64(len(body)), "", strings.NewReader(body))
			checkLive(t, "upload", err)
			var obj file.File
			require.NoError(t, c.GetAppGorm().Where("id = ? AND storage_code = ?", id, cfg.DefaultCode).Take(&obj).Error)
			key := obj.StoragePath
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				if e := driver.Delete(ctx, key); e != nil {
					t.Logf("cleanup pending: %s/%s", prefix, key)
					checkLive(t, "delete", e)
				}
				_, e := driver.Stat(ctx, key)
				if !errors.Is(e, fs.ErrNotExist) {
					checkLive(t, "verify deletion", e)
					t.Fatal("object still present")
				}
				t.Log("cleanup verified")
			})
			info, err := driver.Stat(t.Context(), key)
			checkLive(t, "stat", err)
			require.EqualValues(t, len(body), info.Size)
			for _, mode := range []file.Mode{file.Proxy, file.Direct, file.Auto} {
				access, e := file.IssueAccessURL(c, id, file.Download, mode)
				checkLive(t, "issue", e)
				if mode == file.Proxy {
					require.Equal(t, file.Proxy, access.Mode)
					cleanupDriveToken(t, access.URL)
					w := http_tes.PerformRequest("GET", access.URL, nil, nil)
					require.Equal(t, 200, w.Code)
					require.Equal(t, body, w.Body.String())
					continue
				}
				require.Equal(t, file.Direct, access.Mode)
				client := http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
				resp, e := client.Get(access.URL)
				checkLive(t, "signed GET", e)
				data, e := io.ReadAll(io.LimitReader(resp.Body, 1024))
				resp.Body.Close()
				checkLive(t, "read", e)
				require.Equal(t, 200, resp.StatusCode)
				require.Equal(t, body, string(data))
			}
			// Use the same URL before and after expiry, while the object still exists.
			signer, ok := driver.(storage.ReadPresigner)
			require.True(t, ok)
			signed, err := signer.PresignRead(t.Context(), key, 3*time.Second)
			checkLive(t, "short signature", err)
			client := http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			for _, want := range []int{http.StatusOK, http.StatusForbidden} {
				if want == http.StatusForbidden {
					time.Sleep(5 * time.Second)
				}
				resp, err := client.Get(signed)
				checkLive(t, "expiry GET", err)
				resp.Body.Close()
				require.Equal(t, want, resp.StatusCode)
			}
			t.Log("upload, stat, proxy, direct, auto and expiry verified")
		})
	}
}
