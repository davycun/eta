//go:build eta_sql_integration

package customsql_test

import (
	"bytes"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/app"
	"github.com/davycun/eta/pkg/module/customsql"
	"github.com/davycun/eta/pkg/module/template"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

// 经 Eta 正常启动和已有 APP 的标准迁移接口验证，不手工注册 SQL 路由或数据库模型。
func TestSQLHTTP(t *testing.T) {
	ap, err := app.LoadDefaultApp(global.GetLocalGorm())
	require.NoError(t, err)
	db, err := global.LoadGormSetAppId(ap.ID, ap.GetDatabase())
	require.NoError(t, err)
	schema := dorm.GetDbSchema(db)
	require.True(t, strings.HasPrefix(schema, "eta_wt_"))
	headers := map[string]string{"Content-Type": "application/json", "Authorization": http_tes.LoginToken}
	for i := 0; i < 2; i++ {
		w := http_tes.PerformRequest("POST", "/app/migrate", headers, map[string]any{"app_ids": []string{ap.ID}, "dbs": []string{"db"}})
		var out struct {
			Success bool
			Message string
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out))
		require.True(t, out.Success, "app/migrate %.120s", out.Message)
	}
	db, err = global.LoadGormSetAppId(ap.ID, ap.GetDatabase())
	require.NoError(t, err)
	for _, table := range []string{constants.TableSQLQuery, constants.TableSQLFolder, constants.TableSQLVersion, constants.TableSQLLog} {
		ec, ok := iface.GetEntityConfigByTableName(table)
		require.True(t, ok, table)
		require.True(t, ec.DisableApi && ec.Migrate)
		require.True(t, db.Migrator().HasTable(schema+"."+table), table)
	}
	var ddl []string
	require.NoError(t, db.Raw("select table_name||'.'||column_name||' '||data_type||' '||is_nullable from information_schema.columns where table_schema=? and table_name in ('t_sql_query','t_sql_version','t_sql_folder','t_sql_log') and (table_name='t_sql_query' or column_name in ('source','query_id','note','millis','rows','hit','action','status','snapshot')) order by table_name,ordinal_position", schema).Scan(&ddl).Error)
	for _, col := range []string{"t_sql_query.id character varying NO", "t_sql_query.creator_id character varying NO", "t_sql_query.draft text NO", "t_sql_version.query_id text NO", "t_sql_version.snapshot text NO", "t_sql_log.millis bigint YES"} {
		require.Contains(t, ddl, col)
	}
	var indexes []string
	require.NoError(t, db.Raw("select indexdef from pg_indexes where schemaname=? and tablename in ('t_sql_query','t_sql_version','t_sql_folder','t_sql_log') and indexdef like 'CREATE UNIQUE%'", schema).Scan(&indexes).Error)
	for _, key := range []string{"t_sql_query USING btree (app, code)", "t_sql_version USING btree (query_id, version)"} {
		require.Contains(t, strings.Join(indexes, "\n"), key)
	}
	type M = map[string]any
	for _, op := range strings.Fields("query tables save delete list detail debug execute history publish rollback folder remove_folder logs export progress download") {
		require.Equal(t, 401, http_tes.PerformRequest("POST", "/sql/"+op, nil, M{}).Code, op)
	}
	post := func(path string, in M, status int) any {
		t.Helper()
		w := http_tes.PerformRequest("POST", path, headers, in)
		var r struct {
			Success bool
			Result  any
			Message string
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &r))
		require.Equal(t, status, w.Code, "%s %.100s", path, r.Message)
		require.Equal(t, status == 200, r.Success, "%s %.100s", path, r.Message)
		return r.Result
	}
	code := "sqltest_" + global.GenerateIDStr()
	name := "d_" + code
	require.False(t, db.Migrator().HasTable(schema+"."+name))
	t.Cleanup(func() {
		var models []template.Template
		require.NoError(t, db.Where("code=? AND namespace=?", code, "sqltest").Find(&models).Error)
		if len(models) == 1 {
			require.Equal(t, name, models[0].GetTableName())
			require.NoError(t, db.Exec("DROP TABLE IF EXISTS "+dorm.GetScmTableName(db, name)).Error)
			require.NoError(t, db.Where("id=?", models[0].ID).Delete(&template.Template{}).Error)
			template.DelCache(db, models...)
		}
	})
	post("/template/create", M{"data": []M{{"namespace": "sqltest", "code": code, "title": "SQL测试", "status": "ready", "table": M{"fields": []M{{"name": "label", "title": "标题", "type": "string", "comment": "标题"}}}}}}, 200)
	post("/data/"+code+"/create", M{"data": []M{{"label": "sale"}}}, 200)
	tables := post("/sql/tables", M{}, 200).([]any)
	found := false
	for _, item := range tables {
		if item.(M)["name"] == name {
			found = true
		}
	}
	require.True(t, found)
	folder := post("/sql/folder", M{"name": code}, 200).(M)
	parent := folder["id"]
	t.Cleanup(func() { require.NoError(t, db.Where("id=?", parent).Delete(&customsql.Folder{}).Error) })
	rounds := 0
	switch os.Getenv("ETA_SQL_SAMPLE") {
	case "yes":
		rounds = 5
	case "round":
		rounds = 1
	}
	sql := "SELECT label FROM " + name + " WHERE label=:label"
	if rounds > 0 {
		sql = "SELECT a.label FROM " + name + " a JOIN " + name + " b ON a.label=b.label WHERE a.label=:label GROUP BY a.label"
	}
	params := M{"label": "sale"}
	post("/sql/query", M{"sql": "SELECT * FROM t_sql_query"}, 403)
	result := post("/sql/query", M{"sql": sql, "params": params}, 200).(M)
	require.Equal(t, []any{[]any{"sale"}}, result["rows"])
	d := post("/sql/save", M{"name": "报表", "parent": parent, "code": code, "sql": sql}, 200).(M)
	id := d["id"].(string)
	t.Cleanup(func() {
		require.NoError(t, db.Where("query_id=?", id).Delete(&customsql.Version{}).Error)
		require.NoError(t, db.Where("id=?", id).Delete(&customsql.Query{}).Error)
		require.NoError(t, db.Where("query_id=?", id).Delete(&customsql.ExecutionLog{}).Error)
	})
	require.NotEmpty(t, d["creator_id"])
	post("/sql/remove_folder", M{"id": parent}, 400)
	post("/sql/list", M{}, 200)
	require.NotNil(t, post("/sql/detail", M{"id": id}, 200).(M)["draft"])
	post("/sql/debug", M{"id": id, "params": params}, 200)
	post("/sql/execute", M{"id": id}, 400)
	post("/sql/publish", M{"id": id}, 200)
	result = post("/sql/execute", M{"code": code, "params": params}, 200).(M)
	require.Equal(t, []any{[]any{"sale"}}, result["rows"])
	if rounds > 0 {
		for _, workers := range []int{1, 8} {
			for round := 0; round < rounds; round++ {
				samples := make([]time.Duration, 1000)
				var wg sync.WaitGroup
				start := time.Now()
				for n := 0; n < workers; n++ {
					wg.Go(func() {
						for i := n; i < len(samples); i += workers {
							req := M{"id": id, "params": M{"label": []string{"sale", "other"}[i%2]}}
							before := time.Now()
							w := http_tes.PerformRequest("POST", "/sql/execute", headers, req)
							samples[i] = time.Since(before)
							var response struct {
								Success bool
								Result  struct{ Rows [][]string }
							}
							if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &response) != nil || !response.Success || len(response.Result.Rows) != 1-i%2 {
								t.Errorf("execute status %d", w.Code)
								return
							}
						}
					})
				}
				wg.Wait()
				elapsed := time.Since(start)
				slices.Sort(samples)
				t.Logf("HTTP workers=%d p95=%v rps=%.1f", workers, samples[949], 1000/elapsed.Seconds())
				if t.Failed() {
					t.FailNow()
				}
			}
		}
	}
	other := post("/sql/execute", M{"id": id, "params": M{"label": "other"}}, 200).(M)
	require.Empty(t, other["rows"])
	post("/sql/execute", M{"id": id}, 400)
	history := post("/sql/history", M{"id": id}, 200).([]any)
	require.Len(t, history, 1)
	require.Equal(t, id, history[0].(M)["query_id"])
	post("/sql/rollback", M{"id": id, "version": 1}, 200)
	post("/sql/logs", M{"id": id}, 200)
	task := post("/sql/export", M{"code": code, "params": params}, 200).(M)
	require.Eventually(t, func() bool {
		w := http_tes.PerformRequest("POST", "/sql/progress", headers, task)
		return w.Code == 200 && strings.Contains(w.Body.String(), "已完成")
	}, 10*time.Second, 100*time.Millisecond)
	w := http_tes.PerformRequest("POST", "/sql/download", headers, task)
	require.Equal(t, 200, w.Code)
	book, e := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	require.NoError(t, e)
	defer book.Close()
	value, e := book.GetCellValue("Sheet1", "A2")
	require.NoError(t, e)
	require.Equal(t, "sale", value)
	post("/sql/delete", M{"id": id}, 200)
	post("/sql/remove_folder", M{"id": parent}, 200)
}
