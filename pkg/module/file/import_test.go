package file_test

import (
	"crypto/rand"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/dict"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/davycun/eta/pkg/module/template"
	"github.com/davycun/eta/pkg/module/user"
	"github.com/davycun/eta/pkg/module/user/user2app"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestGenericImport(t *testing.T) {
	c, _ := setup(t)
	uid, token := newDriveUser(t, c)
	_, other := newDriveUser(t, c)
	c.SetContextUserId(uid)
	ns := rand.Text()
	book := excelize.NewFile()
	defer book.Close()
	for cell, value := range map[string]string{"A1": "namespace", "B1": "order", "A2": ns, "B2": "1", "A4": ns, "B4": "bad", "A5": ns, "B5": "2"} {
		require.NoError(t, book.SetCellStr("Sheet1", cell, value))
	}
	data, err := book.WriteToBuffer()
	require.NoError(t, err)
	id, err := file.Upload(c, "rows.xlsx", int64(data.Len()), "", data)
	require.NoError(t, err)
	db := c.GetAppGorm()
	t.Cleanup(func() {
		require.NoError(t, db.Where("namespace = ?", ns).Delete(&dict.Dictionary{}).Error)
		require.NoError(t, db.Where("creator_id = ?", uid).Delete(&entity.DataTask{}).Error)
	})
	post := func(tok, path string, body any) entity.DataTask {
		w := http_tes.PerformRequest("POST", path, map[string]string{"Authorization": tok}, body)
		var response struct {
			Success bool
			Result  struct{ Data entity.DataTask }
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
		require.Equal(t, tok == token, response.Success, "HTTP %d", w.Code)
		return response.Result.Data
	}
	waitTask := func(id string) entity.DataTask {
		t.Helper()
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
			task := post(token, "/task/import/"+id, nil)
			if task.Status == entity.DataTaskFinished || task.Status == entity.DataTaskFailed {
				return task
			}
			time.Sleep(50 * time.Millisecond)
		}
		t.Fatal("等待导入超时")
		return entity.DataTask{}
	}
	body := map[string]string{"file_id": id}
	post(other, "/dict/import", body)
	headers := map[string]string{"Authorization": token}
	for _, invalid := range []any{0, -1, 10001, "abc", 1.5} {
		w := http_tes.PerformRequest("POST", "/dict/import", headers, map[string]any{"file_id": id, "batch_size": invalid})
		require.Equal(t, 400, w.Code)
	}
	w := http_tes.PerformRequest("POST", "/user/import", headers, body)
	require.Equal(t, 400, w.Code)
	require.Contains(t, w.Body.String(), "表头")
	var tasks int64
	require.NoError(t, db.Model(&entity.DataTask{}).Where("creator_id = ?", uid).Count(&tasks).Error)
	require.Zero(t, tasks)
	task := post(token, "/dict/import", body)
	require.NotEmpty(t, task.ID)
	path := "/task/import/" + task.ID
	post(other, path, nil)
	task = waitTask(task.ID)
	require.Equal(t, entity.DataTaskFinished, task.Status)
	require.EqualValues(t, 3, task.Total)
	require.EqualValues(t, 3, task.ProcessedCount)
	require.EqualValues(t, 1, task.FailCount)
	require.NotNil(t, task.FailReason)
	raw, err := json.Marshal(task.FailReason)
	require.NoError(t, err)
	require.Contains(t, string(raw), `"row":4`)
	var got []dict.Dictionary
	require.NoError(t, db.Where("namespace = ?", ns).Order("eid").Find(&got).Error)
	require.Len(t, got, 2)
	require.Equal(t, 2, got[1].Order)
	require.Equal(t, uid, got[1].CreatorId)

	// 同一文件只有在动态表声明相应字段后才可导入。
	code := "imp_" + strings.ToLower(rand.Text())
	table := "d_" + code
	require.False(t, db.Migrator().HasTable(dorm.GetDbSchema(db)+"."+table))
	type M = map[string]any
	fields := []M{{"name": "namespace", "title": "命名空间", "comment": "命名空间", "type": "string", "binding_tag": "required"}, {"name": "order", "title": "序号", "comment": "序号", "type": "string"}}
	def := M{"namespace": "demo", "code": code, "title": "导入", "status": "ready", "table": M{"fields": fields}}
	w = http_tes.PerformRequest("POST", "/template/create", map[string]string{"Authorization": http_tes.LoginToken}, M{"data": []M{def}})
	require.Equal(t, 200, w.Code)
	var model template.Template
	require.NoError(t, db.Where("code = ? AND namespace = ?", code, "demo").Take(&model).Error)
	require.Equal(t, table, model.GetTableName())
	t.Cleanup(func() {
		require.NoError(t, db.Exec("DROP TABLE IF EXISTS "+dorm.GetScmTableName(db, table)).Error)
		require.NoError(t, db.Delete(&model).Error)
		template.DelCache(db, model)
	})
	grantTemplateRead(t, db, model.ID, uid)
	task = post(token, "/data/"+code+"/import", body)
	require.Equal(t, table, task.Tbl)

	task = waitTask(task.ID)
	require.Zero(t, task.FailCount)
	var count int64
	require.NoError(t, dorm.Table(db, table).Where("namespace = ?", ns).Count(&count).Error)
	require.EqualValues(t, 3, count)
	if dorm.GetDbType(db) == dorm.PostgreSQL {
		// xmin 记录插入事务，可直接区分一次批量新增和逐行提交。
		quoted := dorm.GetScmTableName(db, table)
		checkTransactions := func(want int64) {
			t.Helper()
			var transactions int64
			require.NoError(t, db.Raw("SELECT COUNT(DISTINCT xmin::text) FROM "+quoted).Scan(&transactions).Error)
			require.Equal(t, want, transactions)
		}
		checkTransactions(1)
		task = waitTask(post(token, "/data/"+code+"/import", M{"file_id": id, "batch_size": 2}).ID)
		require.Equal(t, entity.DataTaskFinished, task.Status)
		require.Zero(t, task.FailCount)
		checkTransactions(3)
		// 限制后续新增中的第 4 行，触发整批回滚及二分重试。
		require.NoError(t, db.Exec("ALTER TABLE "+quoted+` ADD CONSTRAINT import_valid CHECK ("order" <> 'bad') NOT VALID`).Error)
		task = waitTask(post(token, "/data/"+code+"/import", body).ID)
		require.Equal(t, entity.DataTaskFinished, task.Status)
		require.EqualValues(t, 3, task.ProcessedCount)
		require.EqualValues(t, 1, task.FailCount)
		raw, err = json.Marshal(task.FailReason)
		require.NoError(t, err)
		require.Contains(t, string(raw), `"row":4`)
		require.NoError(t, dorm.Table(db, table).Where("namespace = ?", ns).Count(&count).Error)
		require.EqualValues(t, 8, count)
		checkTransactions(5)

		// 验证默认批量边界和末批，按真实提交的事务分组。
		bulk := excelize.NewFile()
		defer bulk.Close()
		bulkNS := rand.Text()
		require.NoError(t, bulk.SetCellStr("Sheet1", "A1", "namespace"))
		for i := 2; i <= 1002; i++ {
			require.NoError(t, bulk.SetCellStr("Sheet1", "A"+strconv.Itoa(i), bulkNS))
		}
		buffer, err := bulk.WriteToBuffer()
		require.NoError(t, err)
		bulkID, err := file.Upload(c, "bulk.xlsx", int64(buffer.Len()), "", buffer)
		require.NoError(t, err)
		task = waitTask(post(token, "/data/"+code+"/import", M{"file_id": bulkID}).ID)
		require.Equal(t, entity.DataTaskFinished, task.Status)
		require.EqualValues(t, 1001, task.ProcessedCount)
		require.Zero(t, task.FailCount)
		var sizes []int
		require.NoError(t, db.Raw("SELECT COUNT(*) FROM "+quoted+" WHERE namespace = ? GROUP BY xmin::text ORDER BY COUNT(*) DESC", bulkNS).Scan(&sizes).Error)
		require.Equal(t, []int{1000, 1}, sizes)
	}
	old := setting.GetDefault[setting.UriConfig](setting.ConfigUriCategory, setting.ConfigUriName)
	t.Cleanup(func() {
		setting.Registry(setting.Setting{Namespace: constants.NamespaceEta, Category: setting.ConfigUriCategory, Name: setting.ConfigUriName, Content: ctype.Json{Data: old, Valid: true}})
	})
	setting.AddDefaultAdminUri("POST@^/data/"+code+"/create$", "POST@^/dict/create$")
	for _, route := range []string{"/data/" + code + "/import", "/dict/import"} {
		require.Equal(t, 403, http_tes.PerformRequest("POST", route, headers, body).Code)
	}

	users := excelize.NewFile()
	defer users.Close()
	account := "imp" + strings.ToLower(rand.Text())[:10]
	for cell, value := range map[string]string{"A1": "account", "B1": "name", "C1": "password", "A2": account, "B2": "导入用户", "C2": rand.Text()[:8] + "aA9!"} {
		require.NoError(t, users.SetCellStr("Sheet1", cell, value))
	}
	data, err = users.WriteToBuffer()
	require.NoError(t, err)
	id, err = file.Upload(c, "users.xlsx", int64(data.Len()), "", data)
	require.NoError(t, err)
	task = post(token, "/user/import", M{"file_id": id})

	task = waitTask(task.ID)
	local := global.GetLocalGorm()
	var u user.User
	require.NoError(t, local.Where("account = ?", account).Take(&u).Error)
	t.Cleanup(func() {
		user.DelUserCache(u.ID)
		require.NoError(t, local.Where("from_id = ?", u.ID).Delete(&user2app.User2App{}).Error)
		require.NoError(t, local.Delete(&u).Error)
	})
	require.Equal(t, entity.DataTaskFinished, task.Status)
	require.Zero(t, task.FailCount)
	require.Equal(t, "导入用户", u.Name)
	require.NoError(t, local.Model(&user2app.User2App{}).Where("from_id = ? AND to_id = ?", u.ID, c.GetContextAppId()).Count(&count).Error)
	require.EqualValues(t, 1, count)
}
