package file_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/core/migrate"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/dept"
	"github.com/davycun/eta/pkg/module/drive"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/davycun/eta/pkg/module/optlog"
	"github.com/davycun/eta/pkg/module/subscribe"
	"github.com/davycun/eta/pkg/module/template"
	"github.com/davycun/eta/pkg/module/user"
	"github.com/davycun/eta/pkg/module/user/user2app"
	"github.com/davycun/eta/pkg/module/user/user2dept"
	"github.com/stretchr/testify/require"
)

func managerInSecondApp(t *testing.T, a, b *ctx.Context) (string, string, string) {
	t.Helper()
	db := b.GetAppGorm()
	require.NoError(t, db.AutoMigrate(&drive.Drive{}, &optlog.OptLog{}, &subscribe.Subscriber{}, &template.Template{}, &dept.Department{}, &user2dept.User2Dept{}))
	require.NoError(t, (drive.Drive{}).AfterMigrator(db, b))
	uid, tokenA := newDriveUser(t, a)
	t.Cleanup(func() { dept.DelUser2DeptCache(uid) })
	local := global.GetLocalGorm()
	isManager := ctype.NewBoolean(true, true)
	membership := user2app.User2App{IsManager: &isManager}
	membership.FromId, membership.ToId = uid, b.GetContextAppId()
	require.NoError(t, local.Create(&membership).Error)
	t.Cleanup(func() { require.NoError(t, local.Delete(&membership).Error) })
	tokenB := rand.Text()
	require.NoError(t, user.StoreToken(user.TokenInfo{UserId: uid, AppId: b.GetContextAppId(), Token: tokenB, ExpiredAt: time.Now().Add(time.Minute)}))
	t.Cleanup(func() { require.NoError(t, user.DelUserToken(tokenB)) })
	return uid, tokenA, tokenB
}

func TestDriveAppHTTP(t *testing.T) {
	a, storageRoot := setup(t)
	first := a.GetAppGorm()
	require.NoError(t, migrate.NewMigrator(first, a).Migrate(&drive.Drive{}))
	b := secondApp(t, a)
	db := b.GetAppGorm()
	uid, tokenA, tokenB := managerInSecondApp(t, a, b)
	root := drive.Drive{Type: drive.Folder, Name: rand.Text()}
	require.NoError(t, db.Create(&root).Error)
	type obj = map[string]any
	post := func(token, path string, body any, status int) driveResponse {
		t.Helper()
		wrong := a.GetContextAppId()
		if token == tokenA {
			wrong = b.GetContextAppId()
		}
		content := "application/json"
		if _, ok := body.(string); ok {
			content = "application/octet-stream"
		}
		w := http_tes.PerformRequest("POST", path, map[string]string{"Authorization": token, "Content-Type": content, constants.HeaderAppId: wrong}, body)
		require.Equal(t, status, w.Code, path)
		var res struct {
			Success bool
			Result  driveResponse
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		require.Equal(t, status == 200, res.Success)
		if status != 200 {
			require.Empty(t, res.Result.URL)
			require.Empty(t, res.Result.DriveID)
		}
		return res.Result
	}
	// The manager of B must not see or mutate A through a supplied APP header.
	foreignRoot := drive.Drive{Type: drive.Folder, Name: rand.Text()}
	require.NoError(t, first.Create(&foreignRoot).Error)
	t.Cleanup(func() { require.NoError(t, first.Where("id = ?", foreignRoot.ID).Delete(&drive.Drive{}).Error) })
	foreign := drive.Drive{Type: drive.Folder, Name: rand.Text(), ParentID: foreignRoot.ID}
	require.NoError(t, first.Create(&foreign).Error)
	t.Cleanup(func() { require.NoError(t, first.Where("id = ?", foreign.ID).Delete(&drive.Drive{}).Error) })
	post(tokenB, "/drive/query", obj{"view": "children", "parent_id": foreign.ID}, 403)
	post(tokenB, "/drive/update", obj{"data": []obj{{"id": foreign.ID, "updated_at": foreign.UpdatedAt, "name": "blocked"}}}, 403)
	var unchanged drive.Drive
	require.NoError(t, first.Where("id = ?", foreign.ID).Take(&unchanged).Error)
	require.Equal(t, foreign.Name, unchanged.Name)
	path := "/drive/upload?parent_id=" + root.ID + "&name=private.txt"
	body := rand.Text()
	post(tokenA, path, body, 403)
	uploaded := post(tokenB, path, body, 200)
	require.NotEmpty(t, uploaded.DriveID)
	access := obj{"id": uploaded.DriveID, "purpose": "download", "mode": "proxy"}
	post(tokenA, "/drive/access", access, 403)
	post(tokenA, "/drive/query", obj{"view": "children", "parent_id": root.ID}, 403)
	post(tokenA, "/drive/delete", obj{"data": []obj{{"id": uploaded.DriveID, "updated_at": 1}}}, 403)
	url := post(tokenB, "/drive/access", access, 200).URL
	cleanupDriveToken(t, url)
	w := http_tes.PerformRequest("GET", url, map[string]string{constants.HeaderAppId: a.GetContextAppId()}, nil)
	require.Equal(t, 200, w.Code)
	require.Equal(t, body, w.Body.String())
	req := uploadRequest(strings.Repeat(body, 3))
	meta := obj{"name": "parts.txt", "size": req.Size, "sha256": req.SHA256}
	task := post(tokenB, "/file/upload/init", meta, 200)
	require.NotEmpty(t, task.TaskID)
	for _, action := range []string{"/progress", "/complete"} {
		post(tokenA, "/file/upload"+action, obj{"task_id": task.TaskID}, 404)
	}
	post(tokenA, fmt.Sprintf("/file/upload/part?task_id=%s&part_number=1", task.TaskID), body[:10], 404)
	post(tokenB, "/file/upload/progress", obj{"task_id": task.TaskID}, 200)
	var count int64
	require.NoError(t, first.Model(&drive.Drive{}).Where("id = ?", uploaded.DriveID).Count(&count).Error)
	require.Zero(t, count)

	// Fail after Drive has inserted its row and success audit, before File commits.
	// This constraint exists only in the disposable second APP.
	require.NoError(t, db.Exec("ALTER TABLE "+dorm.GetScmTableName(db, constants.TableFileUploadRecord)+" ADD CONSTRAINT reject_binding CHECK (NOT business_bound) NOT VALID").Error)
	failed := rand.Text()
	post(tokenB, path, failed, 500)
	require.NoError(t, db.Model(&drive.Drive{}).Where("parent_id = ?", root.ID).Count(&count).Error)
	require.EqualValues(t, 1, count)
	require.NoError(t, db.Model(&file.File{}).Where("sha256 = ?", uploadRequest(failed).SHA256).Count(&count).Error)
	require.Zero(t, count)
	// A digest hit and a multipart completion use the same binding transaction.
	post(tokenB, "/drive/upload/init", obj{"parent_id": root.ID, "name": "reuse.txt", "size": len(body), "sha256": uploadRequest(body).SHA256}, 500)
	meta["parent_id"] = root.ID
	multipart := post(tokenB, "/drive/upload/init", meta, 200)
	require.Equal(t, "multipart", multipart.Mode)
	content := strings.Repeat(body, 3)
	for n := int64(1); n <= multipart.PartCount; n++ {
		start := (n - 1) * multipart.PartSize
		post(tokenB, fmt.Sprintf("/drive/upload/part?parent_id=%s&task_id=%s&part_number=%d", root.ID, multipart.TaskID, n), content[start:min(start+multipart.PartSize, req.Size)], 200)
	}
	payload := obj{"parent_id": root.ID, "task_id": multipart.TaskID}
	post(tokenB, "/drive/upload/complete", payload, 500)
	pending := post(tokenB, "/drive/upload/progress", payload, 200)
	require.Empty(t, pending.DriveID)
	require.Len(t, pending.Received, int(multipart.PartCount))
	require.NoError(t, db.Model(&drive.Drive{}).Where("parent_id = ?", root.ID).Count(&count).Error)
	require.EqualValues(t, 1, count)
	require.NoError(t, db.Model(&file.UploadRecord{}).Count(&count).Error)
	require.EqualValues(t, 1, count)
	objects, err := os.ReadDir(filepath.Join(storageRoot, "eta-file"))
	require.NoError(t, err)
	require.Len(t, objects, 1)
	var misplaced int64
	require.NoError(t, first.Model(&optlog.OptLog{}).Where("opt_target = ? AND opt_type = ?", root.ID, "drive.upload").Count(&misplaced).Error)
	require.Zero(t, misplaced)
	var logs []optlog.OptLog
	require.NoError(t, db.Where("opt_type = ? AND opt_target = ? AND opt_user_id = ?", "drive.upload", root.ID, uid).Find(&logs).Error)
	var statuses []string
	for _, l := range logs {
		statuses = append(statuses, l.RsStatus)
		require.Empty(t, l.OptContent)
	}
	require.ElementsMatch(t, []string{"success", "failure", "failure", "failure"}, statuses)
	require.NoError(t, db.Exec("ALTER TABLE "+dorm.GetScmTableName(db, constants.TableFileUploadRecord)+" DROP CONSTRAINT reject_binding").Error)
	completed := post(tokenB, "/drive/upload/complete", payload, 200)
	require.NotEmpty(t, completed.DriveID)
	require.Equal(t, completed.DriveID, post(tokenB, "/drive/upload/complete", payload, 200).DriveID)
	parts, err := os.ReadDir(filepath.Join(storageRoot, "eta-part"))
	require.NoError(t, err)
	require.Empty(t, parts)
	require.NoError(t, db.Model(&file.UploadTask{}).Where("id IN ?", []string{task.TaskID, multipart.TaskID}).UpdateColumn("expires_at", 1).Error)
	require.NoError(t, file.CleanupUploads(context.Background(), db, 10))
	require.NoError(t, db.Model(&file.UploadTask{}).Count(&count).Error)
	require.Zero(t, count)
	require.NoError(t, db.Model(&file.File{}).Count(&count).Error)
	require.EqualValues(t, 2, count)
}

// Exercise the HTTP middleware as well as File's streaming code. Passing a
// reader directly to httptest avoids buffering it in the common JSON helper.
func TestDriveUploadInterruptedHTTP(t *testing.T) {
	c, root := setup(t)
	db := c.GetAppGorm()
	require.NoError(t, migrate.NewMigrator(db, c).Migrate(&drive.Drive{}))
	folder := drive.Drive{Type: drive.Folder, Name: rand.Text()}
	require.NoError(t, db.Create(&folder).Error)
	t.Cleanup(func() {
		require.NoError(t, db.Where("id = ? OR parent_id = ?", folder.ID, folder.ID).Delete(&drive.Drive{}).Error)
		require.NoError(t, db.Where("opt_type = ? AND opt_target = ?", "drive.upload", folder.ID).Delete(&optlog.OptLog{}).Error)
	})
	for _, cancelled := range []bool{false, true} {
		rc, cancel := context.WithCancel(t.Context())
		reader := &interruptReader{}
		if cancelled {
			reader.cancel = cancel
		}
		req := httptest.NewRequestWithContext(rc, "POST", "/drive/upload?parent_id="+folder.ID+"&name=interrupted.bin", reader)
		req.ContentLength = 1 << 20
		req.Header.Set("Authorization", http_tes.LoginToken)
		req.Header.Set("Content-Type", "application/octet-stream")
		w := httptest.NewRecorder()
		global.GetGin().ServeHTTP(w, req)
		cancel()
		require.GreaterOrEqual(t, reader.reads, 2)
		require.Equal(t, 500, w.Code)
		require.NotContains(t, w.Body.String(), "drive_id")
	}
	var n int64
	require.NoError(t, db.Model(&drive.Drive{}).Where("parent_id = ?", folder.ID).Count(&n).Error)
	require.Zero(t, n)
	files, err := os.ReadDir(filepath.Join(root, "eta-file"))
	require.NoError(t, err)
	require.Empty(t, files)
	require.NoError(t, db.Model(&optlog.OptLog{}).Where("opt_type = ? AND opt_target = ? AND rs_status = ?", "drive.upload", folder.ID, "failure").Count(&n).Error)
	require.EqualValues(t, 2, n)
}
