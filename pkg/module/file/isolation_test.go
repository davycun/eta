package file_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/cache"
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/dorm/dgorm"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/app"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/stretchr/testify/require"
)

// Use a real second PostgreSQL schema without creating a user-visible APP.
func secondApp(t *testing.T, first *ctx.Context) *ctx.Context {
	t.Helper()
	base := first.GetAppGorm()
	cfg := dorm.GetDbConfig(base)
	id := global.GenerateIDStr()
	cfg.Schema = "eta_file_test_" + strings.ToLower(rand.Text())
	cfg.Key = ""
	require.NoError(t, base.Exec("CREATE SCHEMA "+cfg.Schema).Error)
	t.Cleanup(func() {
		require.NoError(t, base.Exec("DROP SCHEMA "+cfg.Schema+" CASCADE").Error)
	})
	db, err := global.LoadGormSetAppId(id, cfg)
	require.NoError(t, err)
	t.Cleanup(func() {
		global.DeleteGorm(cfg)
		dgorm.CloseGorm(db)
	})
	require.Equal(t, cfg.Schema, dorm.GetDbSchema(db))
	require.NoError(t, db.AutoMigrate(&file.File{}, &file.UploadTask{}, &file.UploadRecord{}, &setting.Setting{}))
	c := first.Clone()
	c.SetContextAppId(id)
	c.SetAppGorm(db)
	c.SetContextGorm(db)
	require.NoError(t, (file.File{}).AfterMigrator(db, c))
	policy := setting.Setting{Category: file.ConfigCategory, Name: file.ConfigName, Namespace: constants.NamespaceEta, Content: ctype.Json{Data: &file.Config{AccessTokenTTLSeconds: 45, UploadThreshold: 50, PartSize: 10}, Valid: true}}
	require.NoError(t, entity.BeforeCreate(&policy.BaseEntity, c))
	require.NoError(t, db.Create(&policy).Error)

	// The connection already exists in this process. Don't put credentials in Redis.
	cfg.GetKey()
	cfg.Password = ""
	cfg.User = ""
	ap := app.App{Database: cfg, Valid: ctype.NewBoolean(true, true)}
	ap.ID = id
	key := constants.RedisKey(constants.AppKey, id)
	require.NoError(t, cache.SetEx(key, ap, time.Minute))
	t.Cleanup(func() { _, err := cache.Del(key); require.NoError(t, err) })
	return c
}

func TestAppIsolation(t *testing.T) {
	first, _ := setup(t)
	second := secondApp(t, first)
	upload := func(c *ctx.Context, body string) string {
		id, err := file.Upload(c, "test.txt", int64(len(body)), "", strings.NewReader(body))
		require.NoError(t, err)
		require.NotEmpty(t, id)
		return id
	}
	body := rand.Text()
	a := upload(first, body)
	b := upload(second, body)
	require.NotEqual(t, a, b)
	require.Equal(t, b, upload(second, body))
	digest := fmt.Sprintf("%x", sha256.Sum256([]byte(body)))
	foreign, err := file.TryReuse(second, a, digest, int64(len(body)))
	require.NoError(t, err)
	require.Empty(t, foreign)
	_, err = file.IssueAccessURL(second, a, file.Download, file.Proxy)
	require.Error(t, err)

	// Identical IDs in different APPs must resolve to different content.
	other := rand.Text()
	otherID := upload(second, other)
	db := second.GetAppGorm()
	result := dorm.Table(db, constants.TableFile).Where("id = ?", otherID).UpdateColumn("id", a)
	require.NoError(t, result.Error)
	require.EqualValues(t, 1, result.RowsAffected)
	for _, tc := range []struct {
		target, wrong *ctx.Context
		expected      string
	}{
		{first, second, body}, {second, first, other},
	} {
		access, err := file.IssueAccessURL(tc.target, a, file.Download, file.Proxy)
		require.NoError(t, err)
		_, token, ok := strings.Cut(access.URL, "?token=")
		require.True(t, ok)
		key := fmt.Sprintf("eta:file:read:%x", sha256.Sum256([]byte(token)))
		rc := context.Background()
		r := global.GetRedis()
		t.Cleanup(func() { r.Del(rc, key) })
		before, err := r.PTTL(rc, key).Result()
		require.NoError(t, err)
		require.Positive(t, before)
		if tc.target == second {
			require.LessOrEqual(t, before, 45*time.Second)
			require.Greater(t, before, 40*time.Second)
		} else {
			require.Greater(t, before, 290*time.Second)
		}
		time.Sleep(50 * time.Millisecond)
		w := http_tes.PerformRequest("GET", access.URL+"&file_id="+b, map[string]string{constants.HeaderAppId: tc.wrong.GetContextAppId()}, nil)
		require.Equal(t, 200, w.Code)
		require.Equal(t, tc.expected, w.Body.String())
		after, err := r.PTTL(rc, key).Result()
		require.NoError(t, err)
		require.Positive(t, after)
		require.Less(t, after, before)
	}
}
