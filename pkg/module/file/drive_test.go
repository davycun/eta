package file_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/core/migrate"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/drive"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/davycun/eta/pkg/module/user"
	"github.com/davycun/eta/pkg/module/user/user2app"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type driveResponse struct {
	file.UploadPlan
	Expires json.RawMessage `json:"expires_at"`
	DriveID string          `json:"drive_id"`
	URL     string          `json:"url"`
}

func drivePost(t *testing.T, path string, body any, status int) driveResponse {
	t.Helper()
	mime := "application/json"
	if _, ok := body.(string); ok {
		mime = "application/octet-stream"
	}
	w := http_tes.PerformRequest("POST", "/drive/"+path, map[string]string{"Authorization": http_tes.LoginToken, "Content-Type": mime}, body)
	var r struct {
		Result  driveResponse
		Success bool
		Message string
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &r))
	require.Equal(t, status, w.Code, "%s: %s", path, r.Message)
	require.Equal(t, status == 200, r.Success)
	require.Empty(t, r.Result.FileID)
	return r.Result
}

func TestDriveUploadHTTP(t *testing.T) {
	c, _ := setup(t)
	db := c.GetAppGorm()
	require.NoError(t, migrate.NewMigrator(db, c).Migrate(&drive.Drive{}))
	root := drive.Drive{Type: drive.Folder, Name: global.GenerateIDStr()}
	other := drive.Drive{Type: drive.Folder, Name: global.GenerateIDStr()}
	require.NoError(t, db.Create(&root).Error)
	t.Cleanup(func() {
		require.NoError(t, db.Where("id IN ? OR parent_id = ?", []string{root.ID, other.ID}, root.ID).Delete(&drive.Drive{}).Error)
	})
	require.NoError(t, db.Create(&other).Error)
	for _, path := range []string{"upload", "upload/init", "upload/part", "upload/progress", "upload/complete", "access"} {
		require.Equal(t, 401, http_tes.PerformRequest("POST", "/drive/"+path, nil, nil).Code)
	}
	body := rand.Text()
	req := uploadRequest(body)
	meta := map[string]any{"name": "a.txt", "parent_id": root.ID, "sha256": req.SHA256, "size": req.Size}
	require.Equal(t, "ordinary", drivePost(t, "upload/init", meta, 200).Mode)
	one := drivePost(t, "upload?name=a.txt&parent_id="+root.ID, body, 200)
	require.NotEmpty(t, one.DriveID)
	reused := drivePost(t, "upload/init", meta, 200)
	require.Equal(t, "reused", reused.Mode)
	require.Equal(t, "a (2).txt", reused.Name)
	require.NotEqual(t, one.DriveID, reused.DriveID)
	var rows []drive.Drive
	require.NoError(t, db.Where("parent_id = ?", root.ID).Find(&rows).Error)
	require.Len(t, rows, 2)
	require.Equal(t, *rows[0].FileID, *rows[1].FileID)
	uploader := c.Clone()
	uploader.SetContextUserId(rows[0].CreatorId)
	require.ErrorIs(t, file.CheckUploadPermission(uploader, []string{*rows[0].FileID}), file.ErrUploadPermission)
	require.Equal(t, "ordinary", postUpload(t, "/init", map[string]any{"name": "a.txt", "sha256": req.SHA256, "size": req.Size}, 200).Mode)
	drivePost(t, "access", map[string]string{"id": root.ID, "purpose": "download"}, 403)
	drivePost(t, "access", map[string]string{"id": one.DriveID, "purpose": "preview", "mode": "direct"}, 400)
	access := drivePost(t, "access", map[string]string{"id": one.DriveID, "purpose": "download"}, 200)
	cleanupDriveToken(t, access.URL)
	for range 2 {
		w := http_tes.PerformRequest("GET", access.URL, nil, nil)
		require.Equal(t, 200, w.Code)
		require.Equal(t, body, w.Body.String())
	}

	t.Run("revocation", func(t *testing.T) { testDriveRevocation(t, c, root.ID, one.DriveID, meta) })
	setConfig(file.Config{UploadThreshold: 4, PartSize: 15})
	body = rand.Text()
	req = uploadRequest(body)
	meta["sha256"], meta["size"] = req.SHA256, req.Size
	plan := drivePost(t, "upload/init", meta, 200)
	require.NotEmpty(t, plan.TaskID)
	task := map[string]string{"task_id": plan.TaskID, "parent_id": root.ID}
	postUpload(t, "/complete", map[string]string{"task_id": plan.TaskID}, 404)
	drivePost(t, "upload/complete", map[string]string{"task_id": plan.TaskID, "parent_id": other.ID}, 404)
	drivePost(t, "upload/complete", task, 409)
	for i := plan.PartCount; i > 0; i-- {
		off := (i - 1) * plan.PartSize
		drivePost(t, fmt.Sprintf("upload/part?parent_id=%s&task_id=%s&part_number=%d", root.ID, plan.TaskID, i), body[off:min(req.Size, off+plan.PartSize)], 200)
	}
	require.Equal(t, []int64{1, 2}, drivePost(t, "upload/progress", task, 200).Received)
	responses := make(chan *httptest.ResponseRecorder, 2)
	for range 2 {
		go func() {
			responses <- http_tes.PerformRequest("POST", "/drive/upload/complete", map[string]string{"Authorization": http_tes.LoginToken, "Content-Type": "application/json"}, task)
		}()
	}
	both := []*httptest.ResponseRecorder{<-responses, <-responses}
	var result driveResponse
	for _, w := range both {
		require.Equal(t, 200, w.Code)
		var r struct {
			Result  driveResponse
			Success bool
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &r))
		require.True(t, r.Success)
		require.Empty(t, r.Result.FileID)
		require.NotEmpty(t, r.Result.DriveID)
		if result.DriveID != "" {
			require.Equal(t, result.DriveID, r.Result.DriveID)
		}
		result = r.Result
	}
	require.NotEmpty(t, result.DriveID)
	require.Equal(t, "a (3).txt", result.Name)
	require.Equal(t, result.DriveID, drivePost(t, "upload/complete", task, 200).DriveID)
	require.Equal(t, result.DriveID, drivePost(t, "upload/progress", task, 200).DriveID)
	var count int64
	require.NoError(t, db.Model(&drive.Drive{}).Where("parent_id = ?", root.ID).Count(&count).Error)
	require.EqualValues(t, 3, count)
	second := secondApp(t, c)
	require.NoError(t, second.GetAppGorm().AutoMigrate(&drive.Drive{}))
	_, err := drive.IssueAccessURL(second, one.DriveID, file.Download, file.Auto)
	require.ErrorIs(t, err, drive.ErrDenied)
}

func TestUploadBindingRollback(t *testing.T) {
	c, root := setup(t)
	body := rand.Text()
	req := uploadRequest(body)
	denied := errors.New("binding denied")
	var candidate string
	_, err := file.UploadBound(c, "rollback.txt", req.Size, req.SHA256, strings.NewReader(body), func(tx *gorm.DB, id string) error {
		candidate = id
		return denied
	})
	require.ErrorIs(t, err, denied)
	require.NotEmpty(t, candidate)
	var count int64
	require.NoError(t, c.GetAppGorm().Model(&file.File{}).Where("id = ?", candidate).Count(&count).Error)
	require.Zero(t, count)
	require.NoError(t, c.GetAppGorm().Model(&file.UploadRecord{}).Where("file_id = ?", candidate).Count(&count).Error)
	require.Zero(t, count)
	require.NoError(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			t.Errorf("unexpected object %s", path)
		}
		return err
	}))
}

func testDriveRevocation(t *testing.T, c *ctx.Context, root, id string, meta map[string]any) {
	c = c.Clone()
	c.SetContextIsManager(true)
	uid, token := newDriveUser(t, c)
	to := drive.Subject{Table: constants.TableUser, ID: uid}
	require.NoError(t, drive.Grant(c, root, to, auth.Read|auth.Create))
	t.Cleanup(func() { require.NoError(t, drive.Revoke(c, root, to)) })
	post := func(path string, body any, status int) driveResponse {
		t.Helper()
		w := http_tes.PerformRequest("POST", "/drive/"+path, map[string]string{"Content-Type": "application/json", http_tes.HeaderAuthorization: token}, body)
		require.Equal(t, status, w.Code, path)
		var r struct {
			Result  driveResponse
			Success bool
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &r))
		require.Equal(t, status == 200, r.Success)
		return r.Result
	}
	require.Equal(t, "ordinary", post("upload/init", meta, 200).Mode)
	preview := map[string]string{"id": id, "purpose": "preview"}
	post("access", preview, 403)
	require.NoError(t, drive.Grant(c, root, to, auth.Read|auth.Create|auth.Usage))
	access := post("access", preview, 200)
	cleanupDriveToken(t, access.URL)
	require.NoError(t, drive.Grant(c, root, to, auth.Read|auth.Create))
	post("access", preview, 403)
	// A previously issued token remains usable until its TTL expires.
	require.Equal(t, 200, http_tes.PerformRequest("GET", access.URL, nil, nil).Code)
	setConfig(file.Config{UploadThreshold: 4, PartSize: 15})
	plan := post("upload/init", meta, 200)
	require.Equal(t, "multipart", plan.Mode)
	task := map[string]string{"parent_id": root, "task_id": plan.TaskID}
	drivePost(t, "upload/progress", task, 404)
	require.NoError(t, drive.Revoke(c, root, to))
	post("upload/progress", task, 403)
	post("upload/complete", task, 403)
	require.NoError(t, drive.Grant(c, root, to, auth.Read|auth.Create))
	require.Equal(t, plan.TaskID, post("upload/progress", task, 200).TaskID)
}

func cleanupDriveToken(t *testing.T, url string) {
	t.Helper()
	_, token, ok := strings.Cut(url, "?token=")
	require.True(t, ok)
	t.Cleanup(func() {
		global.GetRedis().Del(context.Background(), fmt.Sprintf("eta:file:read:%x", sha256.Sum256([]byte(token))))
	})
}

func newDriveUser(t *testing.T, c *ctx.Context) (string, string) {
	t.Helper()
	local := global.GetLocalGorm()
	u := user.NewTestData()
	u.Password = ""
	require.NoError(t, local.Create(&u).Error)
	t.Cleanup(func() {
		user.DelUserCache(u.ID)
		require.NoError(t, local.Delete(&u).Error)
	})
	membership := user2app.User2App{}
	membership.FromId, membership.ToId = u.ID, c.GetContextAppId()
	require.NoError(t, local.Create(&membership).Error)
	t.Cleanup(func() { require.NoError(t, local.Delete(&membership).Error) })
	token := rand.Text()
	require.NoError(t, user.StoreToken(user.TokenInfo{UserId: u.ID, AppId: c.GetContextAppId(), Token: token, ExpiredAt: time.Now().Add(time.Minute)}))
	t.Cleanup(func() { require.NoError(t, user.DelUserToken(token)) })

	return u.ID, token
}
