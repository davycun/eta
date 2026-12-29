package customsql

import (
	"database/sql"
	"slices"
	"sync"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// 每个已发布定义只保存最近一种展开形态。规则和解析器随进程更新。
type planKey struct {
	pool                 *sql.DB
	app, schema, id, src string
	version              int
}

type compiledPlan struct {
	tokens                *pg.ScanResult
	shape, text, revision string
	tables                []string
}

type planCache struct {
	mu    sync.Mutex
	items map[planKey]*compiledPlan
}

const maxPlans = 128

func (c *planCache) get(k planKey) *compiledPlan {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.items[k]
}

func (c *planCache) put(k planKey, old, next *compiledPlan) {
	// 限制每项保留的字符串、切片和 protobuf 节点数，超出时仅执行本次。
	if c == nil || len(next.tokens.Tokens) > 512 || len(next.tables) > 32 ||
		len(k.app)+len(k.schema)+len(k.id)+len(k.src)+len(next.text)+len(next.shape)+len(next.revision) > 32768 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.items[k] != old {
		return
	}
	if c.items == nil {
		c.items = make(map[planKey]*compiledPlan)
	}
	if old == nil && len(c.items) >= maxPlans {
		for key := range c.items {
			delete(c.items, key)
			break
		}
	}
	c.items[k] = next
}

// 与模板授权查询共享一次往返。非关联子查询每次请求只计算一次。
// 缺表、列不可见或版本为空时不复用。表名始终作为值绑定。
// 先按 schema 和表名定位 pg_class，再按 OID 读取每张表的列，
// 避免为整组列做 DISTINCT 计数。每个 OID 在 pg_class 中只占一行。
const catalogRevision = `(SELECT md5(string_agg(c.oid::text||':'||c.xmin::text||':'||
 (SELECT coalesce(string_agg(a.attnum::text||':'||a.xmin::text, ',' ORDER BY a.attnum),'')
 FROM pg_catalog.pg_attribute a WHERE a.attrelid=c.oid AND a.attnum>0),
 ';' ORDER BY c.oid))
 FROM pg_catalog.pg_class c
 WHERE c.relnamespace=pg_catalog.to_regnamespace(pg_catalog.quote_ident(?))
 AND c.relname IN ? HAVING count(*)=?)`

func (s *session) published(k planKey, params map[string]any) (statement, error) {
	old := s.plans.get(k)
	var tokens *pg.ScanResult
	if old != nil {
		tokens = old.tokens
	}
	tokens, shape, args, err := bind(k.src, params, s.system, false, tokens)
	if err != nil {
		return statement{}, err
	}
	if old != nil && old.shape == shape {
		rev, ok := s.authorize(slices.Clone(old.tables))
		if !ok {
			return statement{}, denied
		}
		if rev != "" && rev == old.revision {
			return statement{text: old.text, tables: slices.Clone(old.tables), args: args}, nil
		}
	}
	q, err := rewrite(shape, k.schema, args)
	if err != nil {
		return statement{}, err
	}
	rev, ok := s.authorize(q.tables)
	if !ok {
		return statement{}, denied
	}
	if rev != "" {
		s.plans.put(k, old, &compiledPlan{tokens, shape, q.text, rev, slices.Clone(q.tables)})
	}
	return q, nil
}
