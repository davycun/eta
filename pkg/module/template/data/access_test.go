package data_test

import (
	"crypto/rand"
	"strings"
	"testing"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/filter"
	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/service/hook"
	"github.com/davycun/eta/pkg/eta/plugin/plugin_auth"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/template"
	"github.com/davycun/eta/pkg/module/user/user2dept"
	"github.com/davycun/eta/pkg/module/user/user2role"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestTemplateAccess(t *testing.T) {
	type M = templateBody
	db, admin := templateHTTP(t)
	token, uid := memberToken(t, db)
	member := templatePost(t, token)
	headers := map[string]string{"Authorization": token, "Content-Type": "application/json"}
	anon := map[string]string{"X-App-Id": dorm.GetAppId(db), "Content-Type": "application/json"}
	status := func(want int, path string, h map[string]string, body M) {
		t.Helper()
		w := http_tes.PerformRequest("POST", path, h, body)
		require.Equal(t, want, w.Code, "%s %.180s", path, w.Body.String())
	}
	code := "access_" + strings.ToLower(rand.Text())
	reserveTestTable(t, db, code)
	path := "/data/" + code + "/"
	row := M{"data": []M{{"answer": "yes"}}}
	def := M{"namespace": "demo", "code": code, "title": "survey", "status": "ready", "table": M{"fields": []M{{"name": "answer", "type": "string", "title": "答案", "comment": "答案"}}}}
	admin("/template/create", M{"data": []M{def}})
	model, err := template.LoadByCode(db, code)
	require.NoError(t, err)
	require.Equal(t, "private", model.Type)
	query := M{"filters": []M{{"column": "code", "operator": "=", "value": code}}, "auto_count": true}
	require.Empty(t, member("/template/query", query)["data"])
	status(403, path+"query", headers, M{})
	status(401, path+"create", anon, row)
	grant := M{"from_id": model.ID, "from_table": "t_template", "to_id": uid, "to_table": "t_user", "auth_table": "t_template", "auth_type": 1}
	status(403, "/auth2role/create", headers, M{"data": []M{grant}})
	t.Cleanup(func() {
		require.NoError(t, db.Where("to_id = ? OR auth_table = ?", uid, model.GetTableName()).Delete(&auth.Auth2Role{}).Error)
	})
	admin("/auth2role/create", M{"data": []M{grant}})
	require.Len(t, member("/template/query", query)["data"], 1)
	admin(path+"create", row)
	member(path+"create", row)
	require.Len(t, member(path+"query", M{})["data"], 2)
	perm := auth.Permission{Namespace: "demo", Name: code, TbName: model.GetTableName(), Filters: filter.Filters{{Column: "creator_id", Operator: "=", Value: "$current_user_id"}}}
	perm.ID = global.GenerateIDStr()
	require.NoError(t, db.Create(&perm).Error)
	t.Cleanup(func() { require.NoError(t, db.Where("id = ?", perm.ID).Delete(&perm).Error) })
	rule := M{"from_id": perm.ID, "from_table": "t_permission", "to_id": uid, "to_table": "t_user", "auth_table": model.GetTableName(), "auth_type": 1}
	admin("/auth2role/create", M{"data": []M{rule}})
	got := member(path+"query", M{"auto_count": true, "columns": []string{"creator_id"}})
	require.EqualValues(t, 1, got["total"])
	require.Equal(t, uid, got["data"].([]any)[0].(M)["creator_id"])
	require.EqualValues(t, 1, member("/data/d_"+code+"/count", M{})["total"])
	require.Len(t, admin(path+"query", M{})["data"], 2)
	// One rule for each operation. Reject the entire batch, even when one row is owned.
	all := admin(path+"query", M{"columns": []string{"id", "updated_at", "creator_id"}})["data"].([]any)
	mixed := []M{}
	for _, x := range all {
		r := x.(M)
		mixed = append(mixed, M{"id": r["id"], "updated_at": r["updated_at"]})
	}
	require.NoError(t, db.Model(&auth.Auth2Role{}).Where("from_id = ?", perm.ID).Update("auth_type", 7).Error)
	status(403, path+"delete", headers, M{"data": mixed})
	require.Len(t, admin(path+"query", M{})["data"], 2)
	member(path+"update_by_filters", M{"data": M{"answer": "mine"}, "filters": []M{{"column": "answer", "operator": "=", "value": "yes"}}})
	require.EqualValues(t, 1, admin(path+"count", M{"filters": []M{{"column": "answer", "operator": "=", "value": "mine"}}})["total"])
	// INSERT checks actual stored values before commit.
	require.NoError(t, db.Model(&auth.Auth2Role{}).Where("from_id = ?", perm.ID).Update("auth_type", 8).Error)
	perm.Filters = filter.Filters{{Column: "answer", Operator: "=", Value: "permitted"}}
	require.NoError(t, db.Model(&perm).Select("filters").Updates(&perm).Error)
	status(403, path+"create", headers, row)
	require.Len(t, admin(path+"query", M{})["data"], 2)
	require.NoError(t, db.Model(&auth.Auth2Role{}).Where("from_id = ?", perm.ID).Update("auth_type", 1).Error)
	require.NoError(t, db.Model(&auth.Auth2Role{}).Where("from_id = ?", perm.ID).Update("to_id", "unmatched").Error)
	status(403, path+"query", headers, M{})
	status(403, "/integration/transaction", headers, M{"items": []M{{"command": "create", "entity_code": code, "param": row}, {"command": "query", "entity_code": code, "param": M{}}}})
	require.Len(t, admin(path+"query", M{})["data"], 2)
	require.NoError(t, db.Where("from_id = ?", model.ID).Delete(&auth.Auth2Role{}).Error)
	status(403, path+"create", headers, row)
	role := user2role.User2Role{}
	role.ID, role.FromId, role.ToId = global.GenerateIDStr(), uid, global.GenerateIDStr()
	dept := user2dept.User2Dept{}
	dept.ID, dept.FromId, dept.ToId = global.GenerateIDStr(), uid, global.GenerateIDStr()
	require.NoError(t, db.Create(&role).Error)
	t.Cleanup(func() {
		require.NoError(t, db.Where("id = ?", role.ID).Delete(&role).Error)
		require.NoError(t, db.Where("id = ?", dept.ID).Delete(&dept).Error)
		require.NoError(t, db.Where("from_id = ?", model.ID).Delete(&auth.Auth2Role{}).Error)
	})
	require.NoError(t, db.Create(&dept).Error)
	for kind, id := range map[string]string{"t_role": role.ToId, "t_department": dept.ToId} {
		grant["to_table"], grant["to_id"] = kind, id
		admin("/auth2role/create", M{"data": []M{grant}})
		require.Len(t, member("/template/query", query)["data"], 1)
		require.NoError(t, db.Where("from_id = ?", model.ID).Delete(&auth.Auth2Role{}).Error)
		require.Empty(t, member("/template/query", query)["data"])
	}
	status(403, "/template/update", headers, M{"data": []M{{"id": model.ID, "updated_at": model.UpdatedAt, "type": "public"}}})
	admin("/template/update", M{"data": []M{{"id": model.ID, "updated_at": model.UpdatedAt, "type": "public"}}})
	status(401, path+"create", nil, row)
	w := http_tes.PerformRequest("POST", path+"create", anon, row)
	require.Equal(t, 200, w.Code)
	require.NotContains(t, w.Body.String(), `"data"`)
	require.Contains(t, w.Body.String(), `"rows_affected":1`)
	status(200, path+"create", headers, row)
	for _, method := range []string{"query", "count", "update", "delete", "import", "export"} {
		status(401, path+method, anon, M{})
	}
	old := plugin_auth.PublicSubmissionLimits.PerMinute
	plugin_auth.PublicSubmissionLimits.PerMinute = 0
	t.Cleanup(func() { plugin_auth.PublicSubmissionLimits.PerMinute = old })
	status(403, path+"create", anon, row)
	plugin_auth.PublicSubmissionLimits.PerMinute = old
	status(401, path+"create", map[string]string{"Authorization": "invalid", "X-App-Id": dorm.GetAppId(db)}, row)
	status(403, path+"create", anon, M{"data": []M{{"answer": "yes", "creator_id": uid}}})
	status(403, path+"create", anon, M{"data": []M{{"answer": "yes"}, {"answer": "yes"}}})
	status(403, path+"query", headers, M{})
	require.Len(t, admin(path+"query", M{})["data"], 4)
	require.NoError(t, db.Model(&model).Update("type", "private").Error)
	status(403, path+"create", anon, row)
}

func TestTemplateAccessMigration(t *testing.T) {
	db, post := templateHTTP(t)
	id := dorm.GetAppId(db)
	require.NotEmpty(t, id)
	for range 2 {
		post("/app/migrate", templateBody{"app_ids": []string{id}, "dbs": []string{"db"}})
		require.True(t, db.Migrator().HasColumn(&template.Template{}, "type"))
		require.True(t, db.Migrator().HasColumn(&template.History{}, "h_type"))
	}
}

// Identical user, template ID and code, with grants in only one APP.
// PostgreSQL rolls back both temporary schemas even when an assertion fails.
func TestTemplateAppIsolation(t *testing.T) {
	db, _ := templateHTTP(t)
	if dorm.GetDbType(db) != dorm.PostgreSQL {
		t.Skip("transactional schema fixture requires PostgreSQL")
	}
	tx := db.Begin()
	require.NoError(t, tx.Error)
	defer tx.Rollback()
	uid, id := global.GenerateIDStr(), global.GenerateIDStr()
	var sources []*gorm.DB
	for i := 0; i < 2; i++ {
		conf := dorm.GetDbConfig(db)
		conf.Schema = "access_" + strings.ToLower(rand.Text())
		appDB := tx.Session(&gorm.Session{NewDB: true})
		appDB.NamingStrategy = dorm.NewNamingStrategy(conf)
		dorm.SetAppId(appDB, global.GenerateIDStr())
		require.NoError(t, tx.Exec("CREATE SCHEMA "+conf.Schema).Error)
		for _, name := range []string{"t_template", "r_auth2role", "r_user2role", "r_user2dept"} {
			require.NoError(t, tx.Exec("CREATE TABLE "+dorm.GetScmTableName(appDB, name)+" AS SELECT * FROM "+dorm.GetScmTableName(db, name)+" WHERE false").Error)
		}
		require.NoError(t, dorm.Table(appDB, "t_template").Create(map[string]any{"id": id, "code": "survey", "status": "ready", "creator_id": "other"}).Error)
		if i == 0 {
			require.NoError(t, dorm.Table(appDB, "r_auth2role").Create(map[string]any{"from_id": id, "from_table": "t_template", "auth_table": "t_template", "to_table": "t_user", "to_id": uid, "auth_type": 1}).Error)
		}
		sources = append(sources, appDB)
	}
	for _, i := range []int{0, 1, 0} {
		current := sources[i]
		c := ctx.NewContext()
		c.SetContextUserId(uid)
		c.SetContextAppId(dorm.GetAppId(current))
		c.SetAppGorm(current)
		model := template.Template{Code: "survey"}
		model.ID = id
		template.SetContextTemplate(c, &model)
		opts := iface.SrvOptions{Ctx: c, OriginDB: current, EC: &iface.EntityConfig{Table: *model.GetTable()}}
		cfg := hook.NewSrvConfig(iface.CurdRetrieve, iface.MethodQuery, opts, &dto.Param{}, &dto.Result{})
		err := plugin_auth.TemplateAccess(cfg)
		if i == 0 {
			require.NoError(t, err)
		} else {
			require.ErrorIs(t, err, errs.NoPermission)
		}
	}
}

func TestTemplateDefinitionScope(t *testing.T) {
	type M = templateBody
	db, admin := templateHTTP(t)
	token, uid := memberToken(t, db)
	member := templatePost(t, token)
	headers := map[string]string{"Authorization": token, "Content-Type": "application/json"}
	create := func(post func(string, M) M) template.Template {
		code := "scope_" + strings.ToLower(rand.Text())
		reserveTestTable(t, db, code)
		post("/template/create", M{"data": []M{{"namespace": "demo", "code": code, "title": "原始", "status": "ready", "table": M{"fields": []M{{"name": "label", "title": "名称", "comment": "名称", "type": "string"}}}}}})
		model, err := template.LoadByCode(db, code)
		require.NoError(t, err)
		return model
	}
	a, b := create(member), create(admin)
	require.Equal(t, uid, a.CreatorId)
	ids := []string{a.ID, b.ID}
	for _, route := range []string{"update", "delete"} {
		w := http_tes.PerformRequest("POST", "/template/"+route, headers, M{"data": []M{{"id": a.ID, "updated_at": a.UpdatedAt, "title": "越权"}, {"id": b.ID, "updated_at": b.UpdatedAt, "title": "越权"}}})
		require.Equal(t, 403, w.Code)
	}
	byID := func(column string) []M { return []M{{"column": column, "operator": "in", "value": ids}} }
	require.EqualValues(t, 1, member("/template/count", M{"filters": byID("id")})["total"])
	member("/template/update_by_filters", M{"filters": byID("id"), "data": M{"title": "已修改"}})
	for _, model := range []template.Template{a, b} {
		var got template.Template
		require.NoError(t, db.Where("id = ?", model.ID).Take(&got).Error)
		if model.ID == a.ID {
			require.Equal(t, "已修改", got.Title)
		} else {
			require.Equal(t, "原始", got.Title)
		}
	}
	// History must apply the template scope before counting.
	result := member("/template_history/query", M{"filters": byID("h_id"), "columns": []string{"h_id"}, "auto_count": true})
	for _, item := range result["data"].([]any) {
		require.Equal(t, a.ID, item.(M)["h_id"])
	}
	other, recipient := memberToken(t, db)
	grant := M{"from_table": "t_template", "from_id": a.ID, "auth_table": "t_template", "to_table": "t_user", "to_id": recipient, "auth_type": 1}
	member("/auth2role/create", M{"data": []M{grant}})
	t.Cleanup(func() { require.NoError(t, db.Where("from_id = ?", a.ID).Delete(&auth.Auth2Role{}).Error) })
	require.EqualValues(t, 1, templatePost(t, other)("/template/count", M{"filters": byID("id")})["total"])
	member("/auth2role/delete_by_filters", M{"filters": []M{{"column": "from_id", "operator": "=", "value": a.ID}}})
	require.Empty(t, templatePost(t, other)("/template/query", M{"filters": byID("id")})["data"])
}
