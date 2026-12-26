//go:build cgo

package customsql

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCompile(t *testing.T) {
	for _, s := range []string{"SELECT * FROM d_a", "WITH a AS (select * from d_a) SELECT count(*) FROM a", "SELECT a.id, sum(b.qty) FROM d_a a JOIN d_b b ON a.id=b.id GROUP BY a.id ORDER BY a.id LIMIT 4", "select * from d_a where id in (select id from d_b)", "select '/* if x */' from \"MyTable\""} {
		q, e := compile(s, "app", nil, nil, false)
		require.NoError(t, e, s)
		require.Contains(t, q.text, "app.")
		t.Log(q.text)
	}
	for _, s := range []string{"with x as (select * from x) select * from x, d_a", "select * from other.d_a", "delete from d_a", "select * from d_a; select * from d_b", "select * into x from d_a", "select * from d_a for update", "select pg_sleep(1) from d_a", "with a as (delete from d_a returning *) select * from a", "select * from d_a /* if a */", "select * from d_a where id=:ctx.user_id"} {
		_, e := compile(s, "app", nil, nil, false)
		require.Error(t, e, s)
	}
}
func TestBind(t *testing.T) {
	s := "select * from d_a /* if more */ join d_b on true /* end */ where owner=:ctx.user_id /* if status != null */ and status=:status /* end */"
	p := map[string]any{"status": false}
	sys := map[string]any{"user_id": "a"}
	q, e := compile(s, "app", p, sys, false)
	require.NoError(t, e)
	require.Equal(t, []string{"d_a"}, q.tables)
	require.Equal(t, []any{"a", false}, q.args)
	p["more"] = true
	q, e = compile(s, "app", p, sys, false)
	require.NoError(t, e)
	require.Len(t, q.tables, 2)
}

func TestParameterBoundaries(t *testing.T) {
	sql := "SELECT * FROM d_sales WHERE owner=:ctx.user_id /* if floor != null */ AND amount>=:floor /* end */"
	sys := map[string]any{"user_id": "abc"}
	for _, v := range []any{nil, 0, false, "literal ' /* end */"} {
		q, e := compile(sql, "app", map[string]any{"floor": v}, sys, false)
		require.NoError(t, e)
		if v == nil {
			require.Len(t, q.args, 1)
		} else {
			require.Equal(t, v, q.args[1])
		}
		require.NotContains(t, q.text, "literal")
	}
	for _, p := range []map[string]any{{"ctx.user_id": "other"}, {"ctx": map[string]string{"user_id": "other"}}} {
		_, e := compile(sql, "app", p, sys, false)
		require.ErrorIs(t, e, invalid)
	}
	_, e := compile("SELECT * FROM d_sales WHERE id IN (:ids)", "app", map[string]any{"ids": []any{}}, sys, false)
	require.ErrorIs(t, e, invalid)
}
