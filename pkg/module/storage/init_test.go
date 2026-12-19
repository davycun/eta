package storage

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestStorageLegacyRoutes(t *testing.T) {
	engine := gin.New()
	registerRoutes(engine)
	var got []string
	for _, r := range engine.Routes() {
		got = append(got, r.Method+" "+r.Path)
	}
	require.ElementsMatch(t, []string{
		"GET /storage/public/pre_sign/download", "POST /storage/public/pre_sign/download",
		"GET /storage/pre_sign/download", "POST /storage/pre_sign/download",
		"POST /storage/pre_sign/upload", "GET /storage/download/*filepath", "HEAD /storage/download/*filepath",
		"PUT /storage/upload/*filepath", "POST /storage/upload/*filepath",
		"GET /storage/list_objects", "POST /storage/delete_objects",
	}, got)
}

func TestStoragePublicFolder(t *testing.T) {
	cfg := setting.StorageConfig{PublicFolder: "/public/"}
	cfg.AllowFiletype = ".png,.txt"
	params := []storage.PreSignedParam{{FileName: "/a.txt"}}
	require.NoError(t, preparePreSign(cfg, true, params))
	require.Equal(t, "public/a.txt", params[0].FileName)
	require.EqualValues(t, 900, params[0].Expires)
	require.Error(t, preparePreSign(cfg, true, []storage.PreSignedParam{{FileName: "a.txt"}, {FileName: "b.exe"}}))
	require.Error(t, preparePreSign(cfg, true, []storage.PreSignedParam{{FileName: "../a.txt"}}))
	require.Error(t, preparePreSign(setting.StorageConfig{}, true, params))
}

func TestStorageLocalHTTP(t *testing.T) {
	root := t.TempDir()
	svc := storage.NewStorageSvc(nil, storage.Storage{Platform: "local", RootFolder: root})
	const key = "public/a.txt"
	require.NoError(t, svc.PutLocalStream(key, strings.NewReader("abcdef"), -1))
	for _, method := range []string{"GET", "HEAD"} {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(method, "/storage/download/"+key, nil)
		if method == "GET" {
			c.Request.Header.Set("Range", "bytes=1-3")
		}
		serveLocal(c, root, key)
		if method == "GET" {
			require.Equal(t, http.StatusPartialContent, rec.Code)
			require.Equal(t, "bcd", rec.Body.String())
		} else {
			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, "6", rec.Header().Get("Content-Length"))
			require.Empty(t, rec.Body.String())
		}
	}
	body := httptest.NewRequest("PUT", "/", strings.NewReader("toolong")).Body
	require.Error(t, svc.PutLocalStream(key, http.MaxBytesReader(nil, body, 3), -1))
	b, err := os.ReadFile(filepath.Join(root, key))
	require.NoError(t, err)
	require.Equal(t, "abcdef", string(b))
}
