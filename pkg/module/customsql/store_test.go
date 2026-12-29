package customsql

import (
	"context"
	"errors"
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/core/migrate"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestLifecycle(t *testing.T) {
	db := localDB(t)
	schema := "eta_sql_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	_, e := db.Exec("CREATE SCHEMA " + schema)
	require.NoError(t, e)
	t.Cleanup(func() { _, e := db.Exec("DROP SCHEMA " + schema + " CASCADE"); require.NoError(t, e) })
	_, e = db.Exec("create table " + schema + ".d_sales as select generate_series(1,12) as id")
	require.NoError(t, e)
	g, e := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{NamingStrategy: dorm.NewNamingStrategy(dorm.Database{Schema: schema, Type: "postgres"}), Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, e)
	require.NoError(t, migrate.NewMigrator(g, &ctx.Context{}).Migrate(&Folder{}, &Query{}, &Version{}, &ExecutionLog{}))
	allowed := true

	s := &session{user: "A", app: "A", db: g, schema: schema, allow: func(tables []string) bool { return allowed && len(tables) == 1 && tables[0] == "d_sales" }}
	s.plans = &planCache{}
	s.authorize = func(names []string) (string, bool) { return "v1", s.allow(names) }
	folderResult, e := s.save("folder", Request{Name: "Demo"})
	require.NoError(t, e)
	parent := folderResult.(*Folder).ID
	child, e := s.save("folder", Request{Name: "child", Parent: parent})
	require.NoError(t, e)
	_, e = s.save("folder", Request{ID: parent, Name: "cycle", Parent: child.(*Folder).ID})
	require.ErrorIs(t, e, invalid)
	req := Request{Code: "sales", Parent: parent, Name: "sales", Definition: Definition{SQL: "select id from d_sales order by id limit 10", TTL: 60}}
	item, e := s.save("save", req)
	require.NoError(t, e)
	id := item.(*Query).ID
	_, e = s.save("save", req)
	require.Error(t, e)
	byID := Request{ID: id}
	_, e = s.save("remove_folder", Request{ID: parent})
	require.Error(t, e)
	_, e = s.prepare("execute", byID)
	require.Error(t, e)
	_, e = s.save("publish", byID)
	require.NoError(t, e)
	req.ID = id
	req.SQL = "select id from d_sales limit 5"
	_, e = s.save("save", req)
	require.NoError(t, e)
	q, e := s.prepare("execute", Request{Code: "sales"})
	require.NoError(t, e)
	require.Equal(t, 1, q.version)
	b := server{cache: map[[32]byte]entry{}}
	a := ExecutionLog{}
	for _, hit := range []bool{false, true} {
		r, e := b.run(context.Background(), s, q, Page{}, &a)
		require.NoError(t, e)
		require.Len(t, r.Rows, 10)
		require.Equal(t, hit, a.Hit)
	}
	allowed = false
	_, e = s.prepare("execute", byID)
	require.ErrorIs(t, e, denied)
	allowed = true
	_, e = s.save("publish", byID)
	require.NoError(t, e)
	q, e = s.prepare("execute", byID)
	require.NoError(t, e)
	require.Contains(t, q.text, "LIMIT 5")
	_, e = s.save("rollback", Request{ID: id, Version: 1})
	require.NoError(t, e)
	q, e = s.prepare("execute", byID)
	require.NoError(t, e)
	require.Equal(t, 3, q.version)
	require.Contains(t, q.text, "LIMIT 10")
	s.user = "B"
	_, e = s.prepare("execute", byID)
	require.ErrorIs(t, e, denied)
	s.grants = map[string]auth.Type{id: auth.Usage}
	_, e = s.catalog("detail", byID)
	require.ErrorIs(t, e, denied)
	_, e = s.prepare("execute", byID)
	require.NoError(t, e)
	path := filepath.Join(t.TempDir(), "report.xlsx")
	require.NoError(t, exportBook(s, q.statement, path, &a))
	f, e := excelize.OpenFile(path)
	require.NoError(t, e)
	defer f.Close()
	rows, e := f.GetRows("Sheet1")
	require.NoError(t, e)
	require.Len(t, rows, 11)
	s.permit = func(op string) bool { return op == "execute" }
	request := func(code string) (any, error) {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest("POST", "/sql/execute", strings.NewReader(code))
		return b.dispatch(c, s, "execute")
	}
	response, e := request(`{"code":"sales","page_size":2}`)
	require.NoError(t, e)
	require.Len(t, response.(Result).Rows, 2)
	allowed = false
	_, e = request(`{"code":"sales","page_size":2}`)
	require.ErrorIs(t, e, denied)
	allowed = true
	var entries []ExecutionLog
	require.NoError(t, s.table("t_sql_log").Find(&entries).Error)
	require.Len(t, entries, 2)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	c.Request = httptest.NewRequestWithContext(cancelled, "POST", "/sql/execute", strings.NewReader(`{"code":"sales"}`))
	_, e = b.dispatch(c, s, "execute")
	require.ErrorIs(t, e, context.Canceled)
	j := job{app: s.app, user: s.user, dept: "sales", source: "execute", id: id, tables: q.tables}
	s.system = map[string]any{"dept_id": "sales"}
	s.permit = func(string) bool { return true }
	require.True(t, j.allowed(s))
	allowed = false
	require.False(t, j.allowed(s))
	allowed = true
	s.app = "foreign"
	_, e = s.prepare("execute", byID)
	require.ErrorIs(t, e, denied)
}

// PostgreSQL 临时表类型为 LOCAL TEMPORARY，GORM 的 HasTable 只查 BASE TABLE。
// 用普通表验证迁移幂等，事务回滚同时移除本轮创建的 schema。
func TestRepeatMigration(t *testing.T) {
	db := localDB(t)
	schema := "eta_sql_test_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	g, e := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{NamingStrategy: dorm.NewNamingStrategy(dorm.Database{Schema: schema, Type: "postgres"}), Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, e)
	rollback := errors.New("rollback migration fixture")
	e = g.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec("CREATE SCHEMA " + schema).Error; err != nil {
			return err
		}
		for i := 0; i < 2; i++ {
			if err := migrate.NewMigrator(tx, &ctx.Context{}).Migrate(&Folder{}, &Query{}, &Version{}, &ExecutionLog{}); err != nil {
				return err
			}
		}
		return rollback
	})
	require.ErrorIs(t, e, rollback)
}

func TestCatalogRevision(t *testing.T) {
	db := localDB(t)
	g, e := gorm.Open(postgres.New(postgres.Config{Conn: db}), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	require.NoError(t, e)
	_, e = db.Exec("CREATE TEMPORARY TABLE d_revision (id integer)")
	require.NoError(t, e)
	var schema string
	require.NoError(t, db.QueryRow("SELECT nspname FROM pg_namespace WHERE oid=pg_my_temp_schema()").Scan(&schema))
	s := cachedSession()
	s.authorize = func(names []string) (string, bool) {
		var value string
		require.NoError(t, g.Raw("SELECT "+catalogRevision, schema, names, len(names)).Row().Scan(&value))
		require.NotEmpty(t, value)
		return value, true
	}
	k := planKey{schema: schema, src: "select * from d_revision"}
	_, e = s.published(k, nil)
	require.NoError(t, e)
	old := s.plans.get(k)
	require.NotNil(t, old)
	_, e = s.published(k, nil)
	require.NoError(t, e)
	require.Same(t, old, s.plans.get(k))
	_, e = db.Exec("ALTER TABLE d_revision RENAME COLUMN id TO code")
	require.NoError(t, e)
	_, e = s.published(k, nil)
	require.NoError(t, e)
	require.NotSame(t, old, s.plans.get(k))
}
