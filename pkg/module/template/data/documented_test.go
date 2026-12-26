package data_test

import (
	"crypto/rand"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/app"
	"github.com/davycun/eta/pkg/module/template"
	"github.com/davycun/eta/pkg/module/user"
	"github.com/davycun/eta/pkg/module/user/user2app"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type templateBody = map[string]any

func templateHTTP(t *testing.T) (*gorm.DB, func(string, templateBody) templateBody) {
	t.Helper()

	ap, err := app.LoadDefaultApp(global.GetLocalGorm())
	require.NoError(t, err)
	db, err := global.LoadGormSetAppId(ap.ID, ap.GetDatabase())
	require.NoError(t, err)
	return db, templatePost(t, http_tes.LoginToken)
}

func templatePost(t *testing.T, token string) func(string, templateBody) templateBody {
	t.Helper()
	type M = templateBody
	headers := map[string]string{"Authorization": token, "Content-Type": "application/json"}
	return func(route string, body M) M {
		t.Helper()
		w := http_tes.PerformRequest("POST", route, headers, body)
		var r struct {
			Success bool
			Result  M
			Message string
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &r))
		require.Equal(t, 200, w.Code, "%s %.160s", route, r.Message)
		require.True(t, r.Success, route)
		return r.Result
	}

}

func reserveTestTable(t *testing.T, db *gorm.DB, code string) {
	t.Helper()
	table := "d_" + code
	var count int64
	require.NoError(t, db.Model(&template.Template{}).Where("code = ?", code).Count(&count).Error)
	require.Zero(t, count)
	require.False(t, db.Migrator().HasTable(dorm.GetDbSchema(db)+"."+table))
	// Remove only this test's random table and metadata. Template deletion would rename it.
	t.Cleanup(func() {
		var rows []template.Template
		require.NoError(t, db.Where("code = ? AND namespace = ?", code, "demo").Find(&rows).Error)
		if len(rows) == 0 {
			return
		}
		require.Len(t, rows, 1)
		require.Equal(t, table, rows[0].GetTableName())
		tx := db.Begin()
		defer tx.Rollback()
		require.NoError(t, tx.Exec("DROP TABLE IF EXISTS "+dorm.GetScmTableName(tx, table)).Error)
		require.NoError(t, tx.Where("code = ? AND id = ?", code, rows[0].ID).Delete(&template.Template{}).Error)
		require.NoError(t, tx.Commit().Error)
		template.DelCache(db, rows...)
	})
}

func TestDocumentedTemplate(t *testing.T) {
	type M = templateBody
	db, post := templateHTTP(t)
	code := "inspection_" + strings.ToLower(rand.Text())
	path := "/data/" + code + "/"
	filters := func(k, v string) []M { return []M{{"column": k, "operator": "=", "value": v}} }
	lookup := func() []any {
		t.Helper()
		res := post("/template/query", M{"filters": filters("code", code), "auto_count": true, "page_size": 2, "columns": []string{"id", "code", "namespace", "status", "table"}})
		require.IsType(t, []any{}, res["data"])
		return res["data"].([]any)
	}
	require.Empty(t, lookup())
	require.Equal(t, 401, http_tes.PerformRequest("POST", "/template/query", nil, M{}).Code)
	reserveTestTable(t, db, code)
	table := "d_" + code
	fields := []M{{"name": "device_name", "title": "设备名称", "type": "string", "comment": "设备显示名称", "binding_tag": "required"}, {"name": "outcome", "title": "巡检结果", "type": "string", "comment": "巡检结果编码"}}
	def := M{"namespace": "demo", "code": code, "title": "设备巡检", "status": "ready", "table": M{"fields": fields}}
	created := post("/template/create", M{"data": []M{def}})
	require.EqualValues(t, 1, created["rows_affected"])
	models := lookup()
	require.Len(t, models, 1)
	model := models[0].(M)
	require.NotEmpty(t, model["id"])
	require.Equal(t, code, model["code"])
	require.Equal(t, "ready", model["status"])
	require.Equal(t, table, model["table"].(M)["table_name"])
	require.Len(t, model["table"].(M)["fields"], 2)
	require.Equal(t, []any{}, post(path+"query", M{"columns": []string{"id", "updated_at"}})["data"])
	require.Equal(t, 401, http_tes.PerformRequest("POST", path+"query", nil, M{}).Code)
	rows := []M{{"device_name": "一号泵", "outcome": "ok"}, {"device_name": "二号泵", "outcome": "issue"}}
	require.EqualValues(t, 2, post(path+"create", M{"data": rows})["rows_affected"])
	issue := filters("outcome", "issue")
	res := post(path+"query", M{"filters": issue, "auto_count": true, "columns": []string{"id", "updated_at", "device_name", "outcome"}})
	require.EqualValues(t, 1, res["total"])
	row := res["data"].([]any)[0].(M)
	require.Equal(t, "二号泵", row["device_name"])
	detail := func() M { return post(path+"detail/"+row["id"].(string), M{})["data"].([]any)[0].(M) }
	require.Equal(t, "issue", detail()["outcome"])
	require.EqualValues(t, 1, post(path+"count", M{"filters": issue})["total"])
	require.Len(t, post(path+"aggregate", M{"group_columns": []string{"outcome"}, "aggregate_columns": []M{{"column": "id", "agg_func": "count", "alias": "items"}}})["data"], 2)
	require.Len(t, post(path+"partition", M{"columns": []string{"id", "outcome"}, "partition_columns": []M{{"columns": []string{"outcome"}, "agg_column": "id", "agg_func": "count", "alias": "items"}}})["data"], 2)
	update := post(path+"update", M{"data": []M{{"id": row["id"], "updated_at": row["updated_at"], "outcome": "ok"}}})
	require.Len(t, update["data"].(M)["success_data"], 1)
	require.Equal(t, row["id"], update["data"].(M)["success_data"].([]any)[0].(M)["id"])
	latest := detail()
	require.Equal(t, "ok", latest["outcome"])
	require.Equal(t, "二号泵", latest["device_name"])
	one := filters("device_name", "一号泵")
	require.EqualValues(t, 1, post(path+"update_by_filters", M{"filters": one, "data": M{"outcome": "issue"}})["rows_affected"])
	require.Equal(t, "ok", detail()["outcome"])
	require.EqualValues(t, 1, post(path+"delete", M{"data": []M{{"id": latest["id"], "updated_at": latest["updated_at"]}}})["rows_affected"])
	require.EqualValues(t, 1, post(path+"delete_by_filters", M{"filters": issue})["rows_affected"])
	require.Empty(t, post(path+"query", M{})["data"])
}

// Codes differing only by leading d or underscore must never share records.
func TestTemplateCodeRouting(t *testing.T) {
	// 验证实际注册的路由模式和占位符，下面的 HTTP 请求独立核对外部路径。
	var routes []string
	for _, route := range global.GetGin().Routes() {
		if route.Method == "POST" {
			routes = append(routes, route.Path)
		}
	}
	for _, op := range []string{"create", "query", "export"} {
		require.Contains(t, routes, "/data/:"+constants.TemplateDataParam+"/"+op)
	}

	type M = templateBody
	db, post := templateHTTP(t)
	suffix := "evice_" + strings.ToLower(rand.Text())
	device := "d" + suffix
	codes := []string{suffix, device, "_" + suffix, "dd" + suffix, "d_" + device}
	for _, code := range codes {
		reserveTestTable(t, db, code)
		def := M{"namespace": "demo", "code": code, "title": code, "status": "ready", "table": M{"fields": []M{{"name": "marker", "title": "标记", "type": "string", "comment": "测试表编码"}}}}
		post("/template/create", M{"data": []M{def}})
		post("/data/"+code+"/create", M{"data": []M{{"marker": code}}})
	}
	for _, code := range codes {
		row, err := template.LoadByCode(db, code)
		require.NoError(t, err)
		require.Equal(t, code, row.Code)
		check := func(result M) {
			t.Helper()
			require.Len(t, result["data"], 1)
			require.Equal(t, code, result["data"].([]any)[0].(M)["marker"])
		}
		check(post("/data/"+code+"/query", M{}))
		if code != device {
			// The default physical name of device is itself a code in this APP.
			check(post("/data/d_"+code+"/query", M{}))
		}
		result := post("/integration/transaction", M{"order": true, "items": []M{{"command": "query", "entity_code": code, "param": M{}}}})
		require.Len(t, result["items"], 1)
		check(result["items"].([]any)[0].(M)["result"].(M))
	}
}

// TestTemplateMemberAccess documents the default test APP without extra role grants.
func TestTemplateMemberAccess(t *testing.T) {
	type M = templateBody
	db, _ := templateHTTP(t)
	token, _ := memberToken(t, db)
	post := templatePost(t, token)

	code := "member_" + strings.ToLower(rand.Text())
	reserveTestTable(t, db, code)
	fields := []M{{"name": "device_name", "title": "设备名称", "type": "string", "comment": "设备名称"}}
	body := M{"data": []M{{"namespace": "demo", "title": "设备清单", "code": code, "status": "ready", "table": M{"fields": fields}}}}
	query := M{"filters": []M{{"column": "code", "operator": "=", "value": code}}, "columns": []string{"code", "table"}}

	w := http_tes.PerformRequest("POST", "/template/create", nil, body)
	require.Equal(t, 401, w.Code)
	require.False(t, db.Migrator().HasTable(dorm.GetDbSchema(db)+".d_"+code))
	require.Empty(t, post("/template/query", query)["data"])

	require.EqualValues(t, 1, post("/template/create", body)["rows_affected"])
	require.True(t, db.Migrator().HasTable(dorm.GetDbSchema(db)+".d_"+code))
	defs := post("/template/query", query)["data"].([]any)
	require.Len(t, defs, 1)
	def := defs[0].(M)
	require.Equal(t, code, def["code"])
	columns := def["table"].(M)["fields"].([]any)
	require.Len(t, columns, 1)
	require.Equal(t, "device_name", columns[0].(M)["name"])

	path := "/data/" + code + "/"
	rows := []M{{"device_name": "一号泵"}, {"device_name": "二号泵"}}
	require.EqualValues(t, 2, post(path+"create", M{"data": rows})["rows_affected"])
	got := post(path+"query", M{"columns": []string{"device_name"}})["data"].([]any)
	var names []string
	for _, row := range got {
		names = append(names, row.(M)["device_name"].(string))
	}
	require.ElementsMatch(t, []string{"一号泵", "二号泵"}, names)
}

func memberToken(t *testing.T, db *gorm.DB) (string, string) {
	t.Helper()
	local := global.GetLocalGorm()
	member := user.NewTestData()
	member.Password = ""
	require.NoError(t, local.Create(&member).Error)
	t.Cleanup(func() {
		user.DelUserCache(member.ID)
		require.NoError(t, local.Delete(&member).Error)
	})
	appID := dorm.GetAppId(db)
	require.NotEmpty(t, appID)
	link := user2app.User2App{}
	link.FromId, link.ToId = member.ID, appID
	require.NoError(t, local.Create(&link).Error)
	t.Cleanup(func() { require.NoError(t, local.Delete(&link).Error) })
	require.False(t, user2app.UserIsManagerForApp(member.ID, appID))
	token := rand.Text()
	require.NoError(t, user.StoreToken(user.TokenInfo{
		UserId: member.ID, AppId: appID, Token: token, ExpiredAt: time.Now().Add(time.Minute),
	}))
	t.Cleanup(func() { require.NoError(t, user.DelUserToken(token)) })
	return token, member.ID
}
