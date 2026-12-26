//go:build cgo

package customsql

import (
	"context"
	"database/sql"
	"fmt"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
	"net/url"
	"os"
	"testing"
)

func TestPage(t *testing.T) {
	p, n, e := (Page{Number: 2, Size: 10001}).normalize()
	require.NoError(t, e)
	require.Equal(t, 10000, p.Size)
	require.Equal(t, 10000, n)
	_, _, e = (Page{Size: -1}).normalize()
	require.Error(t, e)
}
func localDB(t *testing.T) *sql.DB {
	t.Helper()
	if os.Getenv("ETA_SQL_TEST") != "yes" {
		t.Skip("设置 ETA_SQL_TEST=yes 使用工作树本地 PostgreSQL")
	}
	data, e := os.ReadFile("../../../.local/config_local.yml")
	require.NoError(t, e)
	var conf struct{ Database map[string]string }
	require.NoError(t, yaml.Unmarshal(data, &conf))
	d := conf.Database
	require.Equal(t, "127.0.0.1", d["host"])
	u := url.URL{Scheme: "postgres", User: url.UserPassword(d["user"], d["password"]), Host: d["host"] + ":" + d["port"], Path: d["dbname"], RawQuery: "sslmode=disable"}
	db, e := sql.Open("pgx", u.String())
	require.NoError(t, e)
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	return db
}
func TestPG(t *testing.T) {
	db := localDB(t)
	_, e := db.Exec("create temporary table d_sales as select generate_series(1,10003) as id")
	require.NoError(t, e)
	for _, a := range []struct {
		s     string
		p     Page
		n     int
		total int64
	}{
		{"select * from d_sales order by id", Page{Number: 2, Size: 10001, Count: true}, 3, 10003},
		{"select * from d_sales order by id limit 50", Page{Number: 3, Size: 20, Count: true}, 10, 50},
		{"select count(*) from d_sales where id>:id", Page{Count: true}, 1, 1},
	} {
		q, e := compile(a.s, "pg_temp", map[string]any{"id": 0}, nil, false)
		require.NoError(t, e)
		r, e := read(context.Background(), db, q, a.p, nil)
		require.NoError(t, e)
		require.Len(t, r.Rows, a.n)
		require.Equal(t, a.total, *r.Total)
		t.Log(fmt.Sprint(r.Rows[0]))
	}
}

func TestResourceLimits(t *testing.T) {
	db := localDB(t)
	_, e := db.Exec("create temporary table d_big as select repeat('a', 8388609) as payload")
	require.NoError(t, e)
	q, e := compile("select payload from d_big", "pg_temp", nil, nil, false)
	require.NoError(t, e)
	r, e := read(context.Background(), db, q, Page{}, nil)
	require.ErrorIs(t, e, limited)
	require.Empty(t, r.Rows)
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	_, e = read(canceled, db, q, Page{}, nil)
	require.Error(t, e)
	for i := 0; i < cap(slots); i++ {
		slots <- struct{}{}
	}
	defer func() {
		for i := 0; i < cap(slots); i++ {
			<-slots
		}
	}()
	_, e = read(context.Background(), db, q, Page{}, nil)
	require.ErrorIs(t, e, limited)
}
