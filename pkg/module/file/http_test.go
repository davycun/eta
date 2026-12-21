package file_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/migrate"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/app"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/drive"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func appContext(t *testing.T) *ctx.Context {
	t.Helper()
	ap, err := app.LoadDefaultApp(global.GetLocalGorm())
	require.NoError(t, err)
	db, err := global.LoadGormSetAppId(ap.ID, ap.GetDatabase())
	require.NoError(t, err)
	c := &ctx.Context{}
	c.SetContextUserId(global.GenerateIDStr())
	c.SetContextAppId(ap.ID)
	c.SetAppGorm(db)
	c.SetContextGorm(db)
	return c
}

func TestFileMigration(t *testing.T) {
	for _, name := range []string{constants.TableFile, constants.TableFileUpload, constants.TableFileUploadRecord} {
		ec, ok := iface.GetEntityConfigByTableName(name)
		require.True(t, ok)
		require.True(t, ec.DisableApi && ec.Migrate && ec.Table.LocatedApp() && !ec.Table.LocatedLocal())
		require.Empty(t, ec.BaseUrl)
	}
	var methods []string
	for _, route := range global.GetGin().Routes() {
		if strings.HasPrefix(route.Path, "/file/") {
			methods = append(methods, route.Method+" "+route.Path)
		}
	}
	require.ElementsMatch(t, []string{"GET /file/content", "HEAD /file/content", "POST /file/upload", "POST /file/upload/init", "POST /file/upload/part", "POST /file/upload/progress", "POST /file/upload/complete"}, methods)
	c := appContext(t)
	for range 2 {
		require.NoError(t, migrate.NewMigrator(c.GetAppGorm(), c).Migrate(&file.File{}, &file.UploadTask{}, &file.UploadRecord{}))
	}
	require.NoError(t, c.GetAppGorm().Find(&[]file.File{}, "1=0").Error)
}

func setup(t *testing.T) (*ctx.Context, string) {
	t.Helper()
	c := appContext(t)
	root := t.TempDir()
	raw, err := json.Marshal(storage.Storage{RootFolder: root})
	require.NoError(t, err)
	old := setting.GetDefault[setting.StorageConfig](setting.ConfigStorageCategory, setting.ConfigStorageName)
	oldFile := setting.GetDefault[file.Config](file.ConfigCategory, file.ConfigName)
	t.Cleanup(func() {
		setting.AddDefaultStorageConfig(old)
		setConfig(oldFile)
	})
	cfg := setting.StorageConfig{DefaultCode: "file-test-" + rand.Text()}
	cfg.Instances = map[string]storage.Instance{cfg.DefaultCode: {Driver: "local", Config: raw}}
	setting.AddDefaultStorageConfig(cfg)
	actual, ok := setting.GetStorageConfig(c.GetAppGorm())
	require.True(t, ok && actual.DefaultCode == cfg.DefaultCode, "requires an APP without a storage override")
	require.NoError(t, migrate.NewMigrator(c.GetAppGorm(), c).Migrate(&file.File{}, &file.UploadTask{}, &file.UploadRecord{}))
	t.Cleanup(func() {
		require.NoError(t, c.GetAppGorm().Where("storage_code = ?", cfg.DefaultCode).Delete(&file.UploadTask{}).Error)
		db := c.GetAppGorm()
		ids := db.Model(&file.File{}).Where("storage_code = ?", cfg.DefaultCode).Select("id")
		require.NoError(t, db.Where("file_id IN (?)", ids).Delete(&file.UploadRecord{}).Error)
		require.NoError(t, db.Where("storage_code = ?", cfg.DefaultCode).Delete(&file.File{}).Error)
	})
	return c, root
}

func setConfig(cfg file.Config) {
	setting.Registry(setting.Setting{Category: file.ConfigCategory, Name: file.ConfigName, Content: ctype.Json{Data: &cfg, Valid: true}})
}

func TestUpload(t *testing.T) {
	c, root := setup(t)
	body := rand.Text()
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
	size := int64(len(body))
	for _, tc := range []struct {
		size   int64
		digest string
	}{{-1, digest}, {size + 1, digest}, {size - 1, digest}, {size, "bad"}, {size, strings.Repeat("0", 64)}, {51 << 20, ""}} {
		id, err := file.Upload(c, "bad", tc.size, tc.digest, strings.NewReader(body))
		require.Error(t, err)
		require.Empty(t, id)
	}
	setConfig(file.Config{AllowedTypes: []string{"image/png"}})
	_, err := file.Upload(c, "fake.png", size, digest, strings.NewReader(body))
	require.Error(t, err)
	setConfig(file.Config{MaxSize: size - 1})
	_, err = file.Upload(c, "name", size, digest, strings.NewReader(body))
	require.Error(t, err)
	setConfig(file.Config{UploadThreshold: size - 1})
	_, err = file.Upload(c, "name", size, digest, strings.NewReader(body))
	require.Error(t, err)
	setConfig(file.Config{MaxSize: size, UploadThreshold: size})
	paths, err := filepath.Glob(filepath.Join(root, "eta-file", "*"))
	require.NoError(t, err)
	require.Empty(t, paths)

	type result struct {
		id  string
		err error
	}
	results := make(chan result, 5)
	for range cap(results) {
		go func() {
			id, e := file.Upload(c, "sample.TXT", size, digest, strings.NewReader(body))
			results <- result{id, e}
		}()
	}
	var first string
	for range cap(results) {
		res := <-results
		require.NoError(t, res.err)
		require.NotEmpty(t, res.id)
		if first == "" {
			first = res.id
		}
		require.Equal(t, first, res.id)
	}
	paths, err = filepath.Glob(filepath.Join(root, "eta-file", "*"))
	require.NoError(t, err)
	require.Len(t, paths, 1)
	var f file.File
	require.NoError(t, c.GetAppGorm().Where("id = ?", first).Take(&f).Error)
	require.Equal(t, digest, f.SHA256)
	require.Equal(t, "text/plain", f.MimeType)
	require.Equal(t, ".txt", f.Extension)
	require.Equal(t, c.GetContextUserId(), f.CreatorId)
	for _, source := range []string{"", global.GenerateIDStr(), first} {
		id, e := file.TryReuse(c, source, digest, size)
		require.NoError(t, e)
		require.Equal(t, source == first, id == first)
	}
	c.SetContextAppId(global.GenerateIDStr())
	_, err = file.IssueAccessURL(c, first, file.Download, file.Proxy)
	require.Error(t, err)
}

func TestContent(t *testing.T) {
	c, _ := setup(t)
	body := rand.Text()
	id, err := file.Upload(c, "a.txt", int64(len(body)), "", strings.NewReader(body))
	require.NoError(t, err)
	_, err = file.IssueAccessURL(c, id, file.Download, file.Direct)
	require.Error(t, err)
	a, err := file.IssueAccessURL(c, id, file.Download, file.Auto)
	require.NoError(t, err)
	require.Equal(t, file.Proxy, a.Mode)
	require.WithinDuration(t, time.Now().Add(300*time.Second), a.ExpiresAt, 2*time.Second)
	_, token, ok := strings.Cut(a.URL, "?token=")
	require.True(t, ok)
	key := fmt.Sprintf("eta:file:read:%x", sha256.Sum256([]byte(token)))
	rc := context.Background()
	t.Cleanup(func() { global.GetRedis().Del(rc, key) })
	headers := map[string]string{"Authorization": http_tes.LoginToken, constants.HeaderAppId: "ignored"}
	for _, suffix := range []string{"", "?token=invalid", "?token=" + token + "&token=bad"} {
		require.Equal(t, 401, http_tes.PerformRequest("GET", file.ContentPath+suffix, headers, nil).Code)
	}
	w := http_tes.PerformRequest("GET", a.URL+"&file_id=ignored", headers, nil)
	require.Equal(t, 200, w.Code)
	require.Equal(t, body, w.Body.String())
	require.Equal(t, "private, no-store", w.Header().Get("Cache-Control"))
	require.Equal(t, 200, http_tes.PerformRequest("HEAD", a.URL, nil, nil).Code)
	w = http_tes.PerformRequest("GET", a.URL, map[string]string{"Range": "bytes=1-3"}, nil)
	require.Equal(t, 206, w.Code)
	require.Equal(t, body[1:4], w.Body.String())
	setConfig(file.Config{AccessTokenTTLSeconds: 1})
	b, err := file.IssueAccessURL(c, id, file.Preview, file.Proxy)
	require.NoError(t, err)
	require.WithinDuration(t, time.Now().Add(time.Second), b.ExpiresAt, time.Second)
	codes := make(chan int, 4)
	for range cap(codes) {
		go func() { codes <- http_tes.PerformRequest("GET", b.URL, nil, nil).Code }()
	}
	for range cap(codes) {
		require.Equal(t, 200, <-codes)
	}
	time.Sleep(1100 * time.Millisecond)
	require.Equal(t, 401, http_tes.PerformRequest("GET", b.URL, nil, nil).Code)
	require.Equal(t, 200, http_tes.PerformRequest("GET", a.URL, nil, nil).Code)
}

func TestSigningModes(t *testing.T) {
	c, _ := setup(t)
	body := rand.Text()
	id, err := file.Upload(c, "a", int64(len(body)), "", strings.NewReader(body))
	require.NoError(t, err)
	cfg, _ := setting.GetStorageConfig(c.GetAppGorm())
	code := cfg.DefaultCode
	cfg.DefaultCode = "other"
	setting.AddDefaultStorageConfig(cfg)
	_, err = file.IssueAccessURL(c, id, file.Download, file.Direct)
	require.Error(t, err)
	raw, err := json.Marshal(storage.Storage{Platform: "aliyun_oss", Endpoint: "https://oss.example.invalid", Https: true, Bucket: "test", AccessKey: "example", SecretKey: "example", Region: "test"})
	require.NoError(t, err)
	cfg.Instances[code] = storage.Instance{Driver: "s3", Config: raw}
	setting.AddDefaultStorageConfig(cfg)
	setConfig(file.Config{DirectTTLSeconds: 42, PublicBaseURL: "https://example.invalid/api/"})
	for _, mode := range []file.Mode{file.Direct, file.Auto} {
		a, e := file.IssueAccessURL(c, id, file.Download, mode)
		require.NoError(t, e)
		require.Equal(t, file.Direct, a.Mode)
		u, e := url.Parse(a.URL)
		require.True(t, e == nil && u.Query().Get("X-Amz-Expires") == "42" && u.Query().Get("X-Amz-Signature") != "")
	}
	a, err := file.IssueAccessURL(c, id, file.Preview, file.Proxy)
	require.NoError(t, err)
	require.Equal(t, file.Proxy, a.Mode)
	require.True(t, strings.HasPrefix(a.URL, "https://example.invalid/api/file/content?token="))
	_, token, _ := strings.Cut(a.URL, "?token=")
	global.GetRedis().Del(context.Background(), fmt.Sprintf("eta:file:read:%x", sha256.Sum256([]byte(token))))
	delete(cfg.Instances, code)
	_, err = file.IssueAccessURL(c, id, file.Download, file.Auto)
	require.Error(t, err)
}

func TestCancelledUpload(t *testing.T) {
	c, root := setup(t)
	rc, cancel := context.WithCancel(context.Background())
	cancel()
	g, _ := gin.CreateTestContext(httptest.NewRecorder())
	g.Request = httptest.NewRequestWithContext(rc, "POST", "/", nil)
	ctx.BindGinContext(c, g)
	_, err := file.Upload(c, "bad", 1, "", strings.NewReader("a"))
	require.ErrorIs(t, err, context.Canceled)
	require.NoDirExists(t, filepath.Join(root, "eta-file"))
}

func TestCaptureGrant(t *testing.T) {
	router := gin.New()
	router.Use(file.CaptureGrant)
	router.GET(file.ContentPath, func(c *gin.Context) {
		require.Equal(t, file.ContentPath, c.Request.RequestURI)
		require.Empty(t, c.Request.URL.RawQuery)
	})
	router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", file.ContentPath+"?token=example", nil))
}

// TestBusinessAccess covers File's side of the authorization boundary. The two
// business records are fixtures, not a replacement for Drive's own RBAC tests.
func TestBusinessAccess(t *testing.T) {
	base, _ := setup(t)
	owner := base.Clone()
	body := rand.Text()
	id, err := file.Upload(owner, "contract.pdf", int64(len(body)), "", strings.NewReader(body))
	require.NoError(t, err)
	reader := owner.Clone()
	reader.SetContextUserId(global.GenerateIDStr())
	db := owner.GetAppGorm()
	require.NoError(t, migrate.NewMigrator(db, owner).Migrate(&drive.Drive{}))
	tx := db.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { require.NoError(t, tx.Rollback().Error) })
	for _, c := range []*ctx.Context{owner, reader} {
		c.SetAppGorm(tx)
		c.SetContextGorm(tx)
	}
	folder := drive.Drive{Type: drive.Folder, Name: global.GenerateIDStr()}
	require.NoError(t, tx.Create(&folder).Error)
	d := drive.Drive{Type: drive.File, Name: "contract.pdf", FileID: &id, ParentID: folder.ID}
	require.NoError(t, tx.Create(&d).Error)
	driveID := d.ID
	g := auth.Auth2Role{FromTable: constants.TableDrive, AuthTable: constants.TableDrive, ToTable: constants.TableUser, AuthType: auth.UsageWithRead}
	g.FromId, g.ToId = driveID, owner.GetContextUserId()
	require.NoError(t, tx.Create(&g).Error)
	require.NoError(t, drive.CheckFilePermission(owner, []string{driveID}))
	require.ErrorIs(t, drive.CheckFilePermission(reader, []string{driveID}), drive.ErrDenied)
	for _, invalid := range []string{folder.ID, global.GenerateIDStr()} {
		_, err = drive.IssueAccessURL(reader, invalid, file.Preview, file.Proxy)
		require.ErrorIs(t, err, drive.ErrDenied)
	}
	_, err = drive.IssueAccessURL(reader, driveID, file.Download, file.Direct)
	require.Error(t, err)
	contract := struct{ driveID, fileID string }{driveID, id}
	for _, tc := range []struct {
		name  string
		issue func() (file.Access, error)
	}{
		{"张三从自己的Drive下载", func() (file.Access, error) { return drive.IssueAccessURL(owner, driveID, file.Download, file.Proxy) }},
		{"李四从已授权合同通过Drive预览", func() (file.Access, error) {
			return drive.IssueAccessURL(reader, contract.driveID, file.Preview, file.Proxy)
		}},
		{"李四从已授权合同直接下载", func() (file.Access, error) {
			return file.IssueAccessURL(reader, contract.fileID, file.Download, file.Proxy)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			access, e := tc.issue()
			require.NoError(t, e)
			_, token, ok := strings.Cut(access.URL, "?token=")
			require.True(t, ok)
			key := fmt.Sprintf("eta:file:read:%x", sha256.Sum256([]byte(token)))
			t.Cleanup(func() { global.GetRedis().Del(context.Background(), key) })
			w := http_tes.PerformRequest("GET", access.URL, nil, nil)
			require.Equal(t, 200, w.Code)
			require.Equal(t, body, w.Body.String())
		})
	}
	// A known logical ID is not a physical file ID or a content credential.
	_, err = file.IssueAccessURL(reader, driveID, file.Preview, file.Proxy)
	require.Error(t, err)
	w := http_tes.PerformRequest("GET", file.ContentPath+"?drive_id="+driveID+"&file_id="+id, map[string]string{"Authorization": http_tes.LoginToken}, nil)
	require.Equal(t, 401, w.Code)
}
