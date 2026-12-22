package file_test

import (
	"crypto/rand"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/core/service"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/stretchr/testify/require"
)

func TestStorageConfigHTTP(t *testing.T) {
	a, rootA := setup(t)
	b := secondApp(t, a)
	_, _, token := managerInSecondApp(t, a, b)
	db := b.GetAppGorm()
	headers := map[string]string{"Authorization": token, "Content-Type": "application/json"}

	request := func(method, path string, body, dest any) {
		t.Helper()
		w := http_tes.PerformRequest(method, path, headers, body)
		require.Equal(t, 200, w.Code, path)
		var res struct {
			Success bool
			Result  json.RawMessage
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		require.True(t, res.Success, path)
		if dest != nil {
			require.NoError(t, json.Unmarshal(res.Result, dest))
		}
	}
	check := func(want string) {
		t.Helper()
		cfg, ok := setting.GetStorageConfig(db)
		require.True(t, ok)
		require.Equal(t, want, cfg.DefaultCode)
	}
	initial, ok := setting.GetStorageConfig(a.GetAppGorm())
	require.True(t, ok)
	check(initial.DefaultCode)
	rootB, other, legacy := t.TempDir(), t.TempDir(), t.TempDir()
	instance := func(root string) storage.Instance {
		i, err := storage.LegacyInstance(storage.Storage{Platform: "local", RootFolder: root})
		require.NoError(t, err)
		return i
	}
	cfg := setting.StorageConfig{
		Storage:     storage.Storage{Platform: "local", RootFolder: legacy},
		DefaultCode: initial.DefaultCode,
		Instances: map[string]storage.Instance{
			initial.DefaultCode: instance(rootB),
			"other":             instance(other),
		},
	}
	// Scope writes to the disposable APP schema while exercising Setting hooks.
	b.SetContextIsManager(true)
	write := func(row setting.Setting) *service.SrvWrapper {
		return service.NewSrvWrapper(constants.TableSetting, b.Clone(), db).SetData(&[]setting.Setting{row})
	}
	row := setting.Setting{Category: setting.ConfigStorageCategory, Name: setting.ConfigStorageName, Namespace: constants.NamespaceEta, Content: ctype.Json{Data: &cfg, Valid: true}}
	require.NoError(t, write(row).Create())
	row = setting.Setting{}
	require.NoError(t, db.Where("category = ? AND name = ?", setting.ConfigStorageCategory, setting.ConfigStorageName).Take(&row).Error)
	upload := func(root, code string) file.File {
		t.Helper()
		data := rand.Text()
		id, err := file.Upload(b, "sample.txt", int64(len(data)), "", strings.NewReader(data))
		require.NoError(t, err)
		var f file.File
		require.NoError(t, db.Where("id = ?", id).Take(&f).Error)
		require.Equal(t, code, f.StorageCode)
		raw, err := os.ReadFile(filepath.Join(root, f.StoragePath))
		require.NoError(t, err)
		require.Equal(t, data, string(raw))
		require.NoFileExists(t, filepath.Join(rootA, f.StoragePath))
		return f
	}
	first := upload(rootB, cfg.DefaultCode)
	cfg.DefaultCode = "other"
	row.Content = ctype.Json{Data: &cfg, Valid: true}
	require.NoError(t, write(row).Update())
	check("other")
	upload(other, "other")
	current, ok := setting.GetStorageConfig(a.GetAppGorm())
	require.True(t, ok)
	require.Equal(t, initial.DefaultCode, current.DefaultCode)
	require.Equal(t, initial.Instances, current.Instances)
	access, err := file.IssueAccessURL(b, first.ID, file.Download, file.Proxy)
	require.NoError(t, err)
	cleanupDriveToken(t, access.URL)
	w := http_tes.PerformRequest("GET", access.URL, nil, nil)
	require.Equal(t, 200, w.Code)
	original, err := os.ReadFile(filepath.Join(rootB, first.StoragePath))
	require.NoError(t, err)
	require.Equal(t, original, w.Body.Bytes())

	// Exercise a matching key in the legacy namespace without touching File content.
	sign := func(op string) string {
		t.Helper()
		var result []storage.PreSignedResult
		request("POST", "/storage/pre_sign/"+op, []storage.PreSignedParam{{FileName: first.StoragePath, DisableAppendTime: true}}, &result)
		require.Len(t, result, 1)
		u, err := url.Parse(result[0].PreSignedUrl)
		require.NoError(t, err)
		return u.RequestURI()
	}
	download := sign("download")
	require.Equal(t, 404, http_tes.PerformRequest("GET", download, nil, nil).Code)
	var entries []storage.ListObjectsResult
	request("GET", "/storage/list_objects?prefix=eta-file", nil, &entries)
	require.Empty(t, entries)
	require.Equal(t, 200, http_tes.PerformRequest("PUT", sign("upload"), nil, "legacy").Code)
	w = http_tes.PerformRequest("GET", download, nil, nil)
	require.Equal(t, 200, w.Code)
	require.Equal(t, "legacy", w.Body.String())
	require.Equal(t, 200, http_tes.PerformRequest("HEAD", download, nil, nil).Code)
	request("GET", "/storage/list_objects?prefix=eta-file", nil, &entries)
	require.Len(t, entries, 1)
	request("POST", "/storage/delete_objects", storage.DeleteObjectsParam{Keys: []string{first.StoragePath}}, nil)
	require.NoFileExists(t, filepath.Join(legacy, first.StoragePath))
	require.Equal(t, original, http_tes.PerformRequest("GET", access.URL, nil, nil).Body.Bytes())
	require.NoError(t, db.Where("id = ?", row.ID).Take(&row).Error)
	require.NoError(t, write(row).Delete())
	check(initial.DefaultCode)
	fallback, ok := setting.GetStorageConfig(db)
	require.True(t, ok)
	require.Equal(t, initial.Instances, fallback.Instances)
}
