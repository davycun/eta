package file_test

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/stretchr/testify/require"
)

func TestUploadPermission(t *testing.T) {
	a, _ := setup(t)
	b := a.Clone()
	b.SetContextUserId(global.GenerateIDStr())
	body := rand.Text()
	put := func(c *ctx.Context, name, body string) string {
		id, err := file.Upload(c, name, int64(len(body)), "", strings.NewReader(body))
		require.NoError(t, err)
		return id
	}
	id := put(a, "first.txt", body)
	require.NoError(t, file.CheckUploadPermission(a, []string{id, id}))
	require.ErrorIs(t, file.CheckUploadPermission(b, []string{id}), file.ErrUploadPermission)
	require.ErrorIs(t, file.CheckUploadPermission(a, []string{id, ""}), file.ErrUploadPermission)
	require.ErrorIs(t, file.CheckUploadPermission(secondApp(t, a), []string{id}), file.ErrUploadPermission)
	require.Equal(t, id, put(b, "second.txt", body))
	require.NoError(t, file.CheckUploadPermission(b, []string{id}))
	other := put(b, "other.txt", rand.Text())
	require.NoError(t, file.CheckUploadPermission(b, []string{id, other}))
	require.ErrorIs(t, file.CheckUploadPermission(a, []string{id, other}), file.ErrUploadPermission)
	var history []file.UploadRecord
	require.NoError(t, a.GetAppGorm().Where("file_id = ?", id).Find(&history).Error)
	require.Len(t, history, 2)
	names := map[string]string{}
	for _, r := range history {
		names[r.CreatorId] = r.Name
	}
	require.Equal(t, map[string]string{a.GetContextUserId(): "first.txt", b.GetContextUserId(): "second.txt"}, names)
}

func TestRecordRollback(t *testing.T) {
	a, root := setup(t)
	c := secondApp(t, a)
	db := c.GetAppGorm()
	// Restrict only the disposable schema so that a record insert fails.
	require.NoError(t, db.Migrator().DropTable(&file.UploadRecord{}))
	body := rand.Text()
	id, err := file.Upload(c, "file", int64(len(body)), "", strings.NewReader(body))
	require.Error(t, err)
	require.Empty(t, id)
	var count int64
	require.NoError(t, db.Model(&file.File{}).Count(&count).Error)
	require.Zero(t, count)
	entries, err := os.ReadDir(filepath.Join(root, "eta-file"))
	require.NoError(t, err)
	require.Empty(t, entries)
}

func postUpload(t *testing.T, path string, body any, status int) file.UploadPlan {
	t.Helper()
	contentType := "application/json"
	if _, ok := body.(string); ok {
		contentType = "application/octet-stream"
	}
	w := http_tes.PerformRequest("POST", "/file/upload"+path, map[string]string{"Authorization": http_tes.LoginToken, "Content-Type": contentType}, body)
	require.Equal(t, status, w.Code)
	var resp struct {
		Success bool            `json:"success"`
		Result  file.UploadPlan `json:"result"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, status == 200, resp.Success)
	require.NotContains(t, w.Body.String(), "storage_path")
	return resp.Result
}

func TestDirectUploadHTTP(t *testing.T) {
	c, _ := setup(t)
	for _, p := range []string{"", "/init", "/part", "/complete", "/progress"} {
		require.Equal(t, 401, http_tes.PerformRequest("POST", "/file/upload"+p, nil, nil).Code)
	}
	body := rand.Text()
	req := uploadRequest(body)
	foreign, err := file.Upload(c, "foreign.txt", req.Size, req.SHA256, strings.NewReader(body))
	require.NoError(t, err)
	meta := map[string]any{"name": "direct.txt", "size": req.Size, "sha256": req.SHA256}
	plan := postUpload(t, "/init", meta, 200)
	require.Equal(t, "ordinary", plan.Mode)
	require.Empty(t, plan.FileID)
	postUpload(t, "?name=direct.txt&sha256=bad", body, 400)
	result := postUpload(t, "?name=direct.txt&sha256="+req.SHA256, body, 200)
	require.Equal(t, foreign, result.FileID)
	require.Equal(t, "direct.txt", result.Name)
	meta["name"] = "reused.txt"
	meta["authorized_file_id"] = foreign
	postUpload(t, "/init", meta, 400)
	delete(meta, "authorized_file_id")
	reused := postUpload(t, "/init", meta, 200)
	require.Equal(t, "reused", reused.Mode)
	require.Equal(t, foreign, reused.FileID)
	var history []file.UploadRecord
	require.NoError(t, c.GetAppGorm().Where("file_id = ? AND creator_id <> ?", foreign, c.GetContextUserId()).Find(&history).Error)
	require.Len(t, history, 2)
	require.ElementsMatch(t, []string{"direct.txt", "reused.txt"}, []string{history[0].Name, history[1].Name})
}

func TestDirectMultipartHTTP(t *testing.T) {
	c, _ := setup(t)
	setConfig(file.Config{UploadThreshold: 4, PartSize: 15})
	body := rand.Text()
	req := uploadRequest(body)
	p := postUpload(t, "/init", map[string]any{"name": req.Name, "size": req.Size, "sha256": req.SHA256}, 200)
	require.Equal(t, "multipart", p.Mode)
	var stored file.UploadTask
	require.NoError(t, c.GetAppGorm().Where("id = ?", p.TaskID).Take(&stored).Error)
	other := c.Clone()
	other.SetContextUserId(stored.CreatorId)
	drivePlan := newTask(t, other, body)
	postUpload(t, "/progress", map[string]string{"task_id": drivePlan.TaskID}, 404)
	postUpload(t, "/complete", map[string]string{"task_id": drivePlan.TaskID}, 404)
	postUpload(t, "/part?task_id="+drivePlan.TaskID+"&part_number=1", body[:15], 404)
	task := map[string]string{"task_id": p.TaskID}
	postUpload(t, "/complete", task, 409)
	for i := p.PartCount; i > 0; i-- {
		offset := (i - 1) * p.PartSize
		postUpload(t, fmt.Sprintf("/part?task_id=%s&part_number=%d", p.TaskID, i), body[offset:min(req.Size, offset+p.PartSize)], 200)
	}
	require.Equal(t, []int64{1, 2}, postUpload(t, "/progress", task, 200).Received)
	completed := postUpload(t, "/complete", task, 200)
	require.NotEmpty(t, completed.FileID)
	require.Equal(t, completed.FileID, postUpload(t, "/complete", task, 200).FileID)
	var count int64
	require.NoError(t, c.GetAppGorm().Model(&file.UploadRecord{}).Where("file_id = ?", completed.FileID).Count(&count).Error)
	require.EqualValues(t, 1, count)
}
