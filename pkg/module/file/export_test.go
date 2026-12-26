package file_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/service"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/dict"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/davycun/eta/pkg/module/template"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

func TestGenericExport(t *testing.T) {
	c, _ := setup(t)
	uid, token := newDriveUser(t, c)
	_, other := newDriveUser(t, c)
	db := c.GetAppGorm()
	ns := rand.Text()
	type M = map[string]any
	h := map[string]string{"Authorization": token}
	oh := map[string]string{"Authorization": other}
	t.Cleanup(func() {
		require.NoError(t, db.Where("namespace = ?", ns).Delete(&dict.Dictionary{}).Error)
		require.NoError(t, db.Where("owner = ?", uid).Delete(&entity.ExportArtifact{}).Error)
		require.NoError(t, db.Where("creator_id = ?", uid).Delete(&entity.DataTask{}).Error)
	})
	getTask := func(route string, body any) entity.DataTask {
		t.Helper()
		w := http_tes.PerformRequest("POST", route, h, body)
		var res struct {
			Success bool
			Message string
			Result  struct{ Data entity.DataTask }
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		require.True(t, res.Success, "HTTP %d: %s", w.Code, res.Message)
		return res.Result.Data
	}
	check := func(route string, body any, want [][]string) string {
		t.Helper()
		task := getTask(route, body)
		require.NotEmpty(t, task.ID)
		path := "/task/export/" + task.ID
		require.Equal(t, 404, http_tes.PerformRequest("POST", path, oh, nil).Code)
		require.Equal(t, 401, http_tes.PerformRequest("POST", path, nil, nil).Code)
		require.Equal(t, 404, http_tes.PerformRequest("POST", "/task/import/"+task.ID, h, nil).Code)
		var last int64
		require.Eventually(t, func() bool {
			task = getTask(path, nil)
			require.GreaterOrEqual(t, task.ProcessedCount, last)
			last = task.ProcessedCount
			return task.Status == entity.DataTaskFinished || task.Status == entity.DataTaskFailed
		}, 20*time.Second, 50*time.Millisecond)
		require.Equal(t, entity.DataTaskFinished, task.Status)
		require.EqualValues(t, len(want)-1, task.Total)
		require.Equal(t, task.Total, task.ProcessedCount)
		path += "/download"
		require.Equal(t, 404, http_tes.PerformRequest("POST", path, oh, nil).Code)
		w := http_tes.PerformRequest("POST", path, h, nil)
		require.Equal(t, 200, w.Code)
		f, err := excelize.OpenReader(w.Body)
		require.NoError(t, err)
		defer f.Close()
		rows, err := f.GetRows("Sheet1")
		require.NoError(t, err)
		require.Equal(t, want, rows)
		return path
	}
	for _, bad := range []M{{"page_size": 1}, {"disable_perm_filter": true}, {"filters": []M{{"column": "missing", "operator": "=", "value": "x"}}}, {"export_fields": []M{{"field": "password"}}}, {"export_name": "../a"}} {
		require.Equal(t, 400, http_tes.PerformRequest("POST", "/dict/export", h, bad).Code)
	}
	var count int64
	require.NoError(t, db.Model(&entity.DataTask{}).Where("creator_id = ?", uid).Count(&count).Error)
	require.Zero(t, count)
	body := M{"filters": []M{{"column": "namespace", "operator": "=", "value": ns}}, "export_fields": []M{{"field": "namespace", "name": "分组"}, {"field": "order"}}, "order_by": []M{{"column": "order", "asc": true}}}
	check("/dict/export", body, [][]string{{"分组", "order"}})
	for _, n := range []int{2, 1} {
		require.NoError(t, db.Create(&dict.Dictionary{Namespace: ns, Order: n}).Error)
	}
	path := check("/dict/export", body, [][]string{{"分组", "order"}, {ns, "1"}, {ns, "2"}})
	// A matching task ID alone must not authorize a file from another APP.
	id := strings.Split(path, "/")[3]
	require.NoError(t, db.Model(&entity.ExportArtifact{}).Where("id = ?", id).Update("app", rand.Text()).Error)
	require.Equal(t, 410, http_tes.PerformRequest("POST", path, h, nil).Code)
	require.NoError(t, db.Model(&entity.ExportArtifact{}).Where("id = ?", id).Update("app", c.GetContextAppId()).Error)
	require.NoError(t, db.Model(&dict.Dictionary{}).Where("namespace = ?", ns).Update("order", 3).Error)
	require.Equal(t, 403, http_tes.PerformRequest("POST", path, h, nil).Code)
	bulk := make([]dict.Dictionary, 2300)
	want := [][]string{{"分组", "order"}}
	for i := range bulk {
		bulk[i] = dict.Dictionary{Namespace: ns + "bulk", Order: i + 1}
		want = append(want, []string{ns + "bulk", strconv.Itoa(i + 1)})
	}
	t.Cleanup(func() { require.NoError(t, db.Where("namespace = ?", ns+"bulk").Delete(&dict.Dictionary{}).Error) })
	require.NoError(t, db.CreateInBatches(bulk, 300).Error)
	body["filters"] = []M{{"column": "namespace", "operator": "=", "value": ns + "bulk"}}
	check("/dict/export", body, want)
	code := "exp_" + strings.ToLower(rand.Text())
	def := M{"namespace": "demo", "code": code, "title": "导出", "status": "ready", "table": M{"fields": []M{{"name": "label", "title": "名称", "comment": "名称", "type": "string"}}}}
	w := http_tes.PerformRequest("POST", "/template/create", map[string]string{"Authorization": http_tes.LoginToken}, M{"data": []M{def}})
	require.Equal(t, 200, w.Code)
	var model template.Template
	require.NoError(t, db.Where("code = ?", code).Take(&model).Error)
	table := model.GetTableName()
	t.Cleanup(func() {
		require.NoError(t, db.Exec("DROP TABLE IF EXISTS "+dorm.GetScmTableName(db, table)).Error)
		require.NoError(t, db.Delete(&model).Error)
		template.DelCache(db, model)
	})
	grantTemplateRead(t, db, model.ID, uid)
	var pathForTemplate string
	base := "/data/" + code
	require.Equal(t, 200, http_tes.PerformRequest("POST", base+"/create", h, M{"data": []M{{"label": "001"}}}).Code)
	for _, input := range []M{{"export_fields": []M{{"field": "label"}}}, {"export_fields": []M{{"field": "label"}}, "filters": []M{}}} {
		pathForTemplate = check(base+"/export", input, [][]string{{"label"}, {"001"}})
	}
	require.NoError(t, db.Where("from_id = ? AND to_id = ?", model.ID, uid).Delete(&auth.Auth2Role{}).Error)
	require.Equal(t, 403, http_tes.PerformRequest("POST", pathForTemplate, h, nil).Code)
	require.NoError(t, db.Model(&entity.ExportArtifact{}).Where("owner = ?", uid).Update("expires_at", 1).Error)
	require.Equal(t, 410, http_tes.PerformRequest("POST", path, h, nil).Code)
	// Only expire artifacts created by this test.
	require.NoError(t, service.CleanupExports(context.Background(), db, 100))
	require.NoError(t, db.Model(&entity.ExportArtifact{}).Where("owner = ?", uid).Count(&count).Error)
	require.Zero(t, count)

	// Pause publication after all rows have been merged, then fail storage.
	cfg, _ := setting.GetStorageConfig(db)
	inst := cfg.Instances[cfg.DefaultCode]
	entered, release := make(chan struct{}), make(chan struct{})
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()
	inst.Driver = "export-test-" + rand.Text()
	require.NoError(t, storage.Register(inst.Driver, func(raw json.RawMessage) (storage.Driver, error) {
		local, e := (storage.Instance{Driver: "local", Config: raw}).NewDriver()
		return blockedExport{local, entered, release}, e
	}))
	cfg.Instances[cfg.DefaultCode] = inst
	setting.AddDefaultStorageConfig(cfg)
	body["filters"] = []M{{"column": "namespace", "operator": "=", "value": ns}}
	task := getTask("/dict/export", body)
	path = "/task/export/" + task.ID
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		t.Fatal("storage did not start")
	}
	task = getTask(path, nil)
	require.Equal(t, entity.DataTaskMerging, task.Status)
	require.EqualValues(t, 2, task.Total)
	require.Equal(t, task.Total, task.ProcessedCount)
	require.Equal(t, 409, http_tes.PerformRequest("POST", path+"/download", h, nil).Code)
	unblock()
	require.Eventually(t, func() bool { return getTask(path, nil).Status == entity.DataTaskFailed }, 5*time.Second, 50*time.Millisecond)
	require.Equal(t, 409, http_tes.PerformRequest("POST", path+"/download", h, nil).Code)
	require.NotContains(t, http_tes.PerformRequest("POST", path, h, nil).Body.String(), "provider details")
}

type blockedExport struct {
	storage.Driver
	entered, release chan struct{}
}

func (d blockedExport) Put(rc context.Context, key string, r io.Reader, size int64) error {
	close(d.entered)
	select {
	case <-rc.Done():
		return rc.Err()
	case <-d.release:
		return errors.New("provider details")
	}
}

func grantTemplateRead(t *testing.T, db *gorm.DB, id, uid string) {
	t.Helper()
	w := http_tes.PerformRequest("POST", "/auth2role/create", map[string]string{"Authorization": http_tes.LoginToken}, map[string]any{"data": []map[string]any{{"from_table": "t_template", "auth_table": "t_template", "from_id": id, "to_table": "t_user", "to_id": uid, "auth_type": 1}}})
	require.Equal(t, 200, w.Code)
	t.Cleanup(func() {
		require.NoError(t, db.Where("from_id = ? AND to_id = ?", id, uid).Delete(&auth.Auth2Role{}).Error)
	})
}
