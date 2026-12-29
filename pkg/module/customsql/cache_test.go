package customsql

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func cachedSession() *session {
	return &session{plans: &planCache{}, authorize: func([]string) (string, bool) { return "v1", true }}
}

func TestCachedBindings(t *testing.T) {
	s := cachedSession()
	k := planKey{app: "a", schema: "app", id: "report", version: 1, src: "select * from d_a /* if more */ join d_b on true /* end */ where owner=:ctx.user_id and id in (:ids)"}
	p := map[string]any{"ids": []any{1, 2}}
	s.system = map[string]any{"user_id": "alice"}
	q, e := s.published(k, p)
	require.NoError(t, e)
	q.tables[0] = "changed"
	old := s.plans.get(k)
	require.NotNil(t, old)
	s.system["user_id"] = "bob"
	p["ids"] = []any{3, 4}
	q, e = s.published(k, p)
	require.NoError(t, e)
	require.Same(t, old, s.plans.get(k))
	require.Equal(t, []any{"bob", 3, 4}, q.args)
	require.Equal(t, []string{"d_a"}, q.tables)
	for _, bad := range []map[string]any{nil, {"ids": []any{}}, {"ids": 1, "ctx.user_id": "other"}, {"ids": 1, "more": "invalid"}} {
		_, e = s.published(k, bad)
		require.ErrorIs(t, e, invalid)
	}
	s.authorize = func([]string) (string, bool) { return "", false }
	_, e = s.published(k, p)
	require.ErrorIs(t, e, denied)

	s.authorize = func([]string) (string, bool) { return "v2", true }
	_, e = s.published(k, p)
	require.NoError(t, e)
	require.NotSame(t, old, s.plans.get(k))
	p["more"] = true
	p["ids"] = []any{5}
	q, e = s.published(k, p)
	require.NoError(t, e)
	require.Equal(t, []string{"d_a", "d_b"}, q.tables)
	require.Equal(t, []any{"bob", 5}, q.args)
	require.NotContains(t, q.text, "$3")
	for _, change := range []func(*planKey){
		func(x *planKey) { x.pool = &sql.DB{} },
		func(x *planKey) { x.app = "b" },
		func(x *planKey) { x.schema = "other" },
		func(x *planKey) { x.version++ },
		func(x *planKey) { x.src += " " },
		func(x *planKey) { x.id = "other" },
	} {
		other := k
		change(&other)
		require.Nil(t, s.plans.get(other))
	}
	s.plans = &planCache{}
	s.authorize = func([]string) (string, bool) { return "", true }
	_, e = s.published(k, p)
	require.NoError(t, e)
	require.Nil(t, s.plans.get(k))
}

func TestPlanCapacity(t *testing.T) {
	s := cachedSession()
	var wg sync.WaitGroup
	for n := 0; n < 4; n++ {
		wg.Go(func() {
			for i := 0; i < maxPlans+5; i++ {
				k := planKey{schema: "app", id: fmt.Sprint(i), src: reportSQL}
				q, e := s.published(k, map[string]any{"label": n})
				if e != nil || len(q.args) != 1 || q.args[0] != n {
					t.Errorf("binding %d: %v", n, e)
					return
				}
			}
		})
	}
	wg.Wait()
	require.Len(t, s.plans.items, maxPlans)
}

func TestHotLatency(t *testing.T) {
	s := cachedSession()
	k := planKey{schema: "app", src: reportSQL}
	measureCompile(t, func(p map[string]any) (statement, error) { return s.published(k, p) })
}

func BenchmarkPublished(b *testing.B) {
	s := cachedSession()
	k := planKey{schema: "app", src: reportSQL}
	p := map[string]any{"label": "sale"}
	for b.Loop() {
		if _, err := s.published(k, p); err != nil {
			b.Fatal(err)
		}
	}
}

func TestCacheAdmission(t *testing.T) {
	s := cachedSession()
	k := planKey{schema: "app", src: "delete from d_sales"}
	_, e := s.published(k, nil)
	require.ErrorIs(t, e, invalid)
	require.Empty(t, s.plans.items)
	k.src = "select * from d_sales" + strings.Repeat(" ", 32768)
	_, e = s.published(k, nil)
	require.NoError(t, e)
	require.Empty(t, s.plans.items)
	k.src = "select * from d_sales"
	_, e = s.published(k, nil)
	require.NoError(t, e)
	old := s.plans.get(k)
	s.plans.put(k, nil, &compiledPlan{tokens: old.tokens, text: "obsolete"})
	require.Same(t, old, s.plans.get(k))
}
