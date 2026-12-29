package customsql

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"

	pg "github.com/pganalyze/pg_query_go/v6"
	pr "google.golang.org/protobuf/reflect/protoreflect"
)

var (
	invalid   = errors.New("查询或参数不符合只读查询规则")
	denied    = errors.New("没有查询权限")
	limited   = errors.New("查询超过资源限制")
	condition = regexp.MustCompile(`^if +([a-zA-Z_][a-zA-Z_0-9]*)( *!= *null)?$`)
	binding   = regexp.MustCompile(`^:(ctx\.)?[A-Za-z_][A-Za-z_0-9]*`)
)

type statement struct {
	text   string
	args   []any
	tables []string
}

func bind(src string, params, system map[string]any, validate bool, tokens *pg.ScanResult) (*pg.ScanResult, string, []any, error) {
	for k := range params {
		if strings.HasPrefix(k, "ctx.") || k == "ctx" {
			return nil, "", nil, invalid
		}
	}
	if len(src) > 65536 || strings.ContainsRune(src, 0) {
		return nil, "", nil, invalid
	}
	if tokens == nil {
		var e error
		tokens, e = scanSQL(src)
		if e != nil {
			return nil, "", nil, e
		}
	}
	sql, args, e := expand(src, params, system, validate, tokens)
	return tokens, sql, args, e
}

// 只将 PostgreSQL 识别出的块注释和冒号作为指令，保留字面量内容。
func expand(src string, params, system map[string]any, validate bool, tokens *pg.ScanResult) (string, []any, error) {
	stack := []bool{true}
	var out strings.Builder
	var args []any
	skip := 0
	for _, tok := range tokens.Tokens {
		start, end := int(tok.Start), int(tok.End)
		if start < skip {
			continue
		}
		raw := src[start:end]
		on := stack[len(stack)-1]
		if tok.Token == pg.Token_C_COMMENT {
			expr := strings.TrimSpace(raw[2 : len(raw)-2])
			if expr == "end" {
				if len(stack) == 1 {
					return "", nil, invalid
				}
				stack = stack[:len(stack)-1]
				continue
			}
			m := condition.FindStringSubmatch(expr)
			if m == nil || len(stack) > 16 {
				return "", nil, invalid
			}
			v := params[m[1]]
			enabled := v != nil
			if m[2] == "" && enabled && !validate {
				b, ok := v.(bool)
				if !ok {
					return "", nil, invalid
				}
				enabled = b
			}
			stack = append(stack, on && (validate || enabled))
			continue
		}
		if !on || tok.Token == pg.Token_SQL_COMMENT {
			continue
		}
		if tok.Token == pg.Token_PARAM {
			return "", nil, invalid
		}
		out.WriteByte(' ')
		if raw == ":" {
			key := binding.FindString(src[start:])
			if key == "" {
				return "", nil, invalid
			}
			skip = start + len(key)
			name := key[1:]
			val, ok := params[name]
			if strings.HasPrefix(name, "ctx.") {
				val, ok = system[name[4:]]
				ok = ok && val != nil && val != ""
			}
			if !ok && !validate {
				return "", nil, invalid
			}
			vals, array := val.([]any)
			if !array {
				vals = []any{val}
			}
			if len(vals) == 0 || len(args)+len(vals) > 4096 {
				return "", nil, invalid
			}
			for i, v := range vals {
				if i > 0 {
					out.WriteByte(',')
				}
				args = append(args, v)
				fmt.Fprintf(&out, "$%d", len(args))
			}
		} else {
			out.WriteString(raw)
		}
	}
	if len(stack) != 1 {
		return "", nil, invalid
	}
	return out.String(), args, nil
}

func compile(src, schema string, params, system map[string]any, validate bool) (statement, error) {
	_, sql, args, e := bind(src, params, system, validate, nil)
	if e != nil {
		return statement{}, e
	}
	return rewrite(sql, schema, args)
}

func rewrite(sql, schema string, args []any) (statement, error) {
	var q statement
	tree, e := parseSQL(sql)
	if e != nil {
		return q, e
	}
	if len(tree.Stmts) != 1 || schema == "" {
		return q, invalid
	}
	root := tree.Stmts[0].Stmt.GetSelectStmt()
	if root == nil {
		return q, invalid
	}
	physical := map[string]bool{}
	cte := map[string]bool{}
	if w := root.WithClause; w != nil {
		if w.Recursive || len(w.Ctes) > 32 {
			return q, invalid
		}
		for _, node := range w.Ctes {
			c := node.GetCommonTableExpr()
			if c == nil || c.Ctequery.GetSelectStmt() == nil {
				return q, invalid
			}
			// CTE 内部仅允许引用已声明的别名，避免同名物理表被当作别名跳过授权。
			if cte[c.Ctename] {
				return q, invalid
			}
			for _, other := range w.Ctes {
				name := other.GetCommonTableExpr().GetCtename()
				if !cte[name] && !inspect(c.Ctequery.ProtoReflect(), func(m pr.Message) bool { v, ok := m.Interface().(*pg.RangeVar); return !ok || v.Relname != name }) {
					return q, invalid
				}
			}
			cte[c.Ctename] = true
		}
	}
	if !inspect(root.ProtoReflect(), func(m pr.Message) bool {
		switch n := m.Interface().(type) {
		case *pg.SelectStmt:
			return n.IntoClause == nil && len(n.LockingClause) == 0 && (n == root || n.WithClause == nil)
		case *pg.RangeVar:
			if n.Catalogname != "" || n.Schemaname != "" {
				return false
			}
			if !cte[n.Relname] {
				physical[n.Relname] = true
				n.Schemaname = schema
				n.Inh = false
			}
		case *pg.FuncCall:
			if len(n.Funcname) != 1 {
				return false
			}
			switch n.Funcname[0].GetString_().GetSval() {
			case "count", "sum", "avg", "min", "max", "lower", "upper", "length", "round", "abs", "date_trunc", "to_char", "row_number", "rank", "dense_rank", "lag", "lead", "trim", "concat", "substring", "string_agg", "bool_and", "bool_or":
				return true
			default:
				return false
			}
		case *pg.A_Expr:
			if len(n.Name) > 1 {
				return false
			}
		case *pg.SortBy:
			if len(n.UseOp) > 0 {
				return false
			}
		default:
			switch string(m.Descriptor().Name()) {
			case "Node", "JoinExpr", "RangeSubselect", "String", "Integer", "Boolean", "Float", "BitString", "List", "A_Const", "A_Star", "ResTarget", "ColumnRef", "Alias", "ParamRef", "BoolExpr", "BooleanTest", "NullTest", "SubLink", "WithClause", "CommonTableExpr", "CaseExpr", "CaseWhen", "CoalesceExpr", "MinMaxExpr", "WindowDef", "GroupingSet", "GroupingFunc":
				return true
			default:
				return false
			}
		}
		return true
	}) || len(physical) == 0 {
		return q, invalid
	}
	q.text, e = deparseSQL(tree)
	if e != nil {
		return q, e
	}
	q.args = args
	for name := range physical {
		q.tables = append(q.tables, name)
	}
	sort.Strings(q.tables)
	return q, nil
}

func inspect(m pr.Message, visit func(pr.Message) bool) bool {
	if !visit(m) {
		return false
	}
	ok := true
	m.Range(func(f pr.FieldDescriptor, v pr.Value) bool {
		if f.Message() == nil {
			return true
		}
		if f.IsList() {
			l := v.List()
			for i := 0; i < l.Len() && ok; i++ {
				ok = inspect(l.Get(i).Message(), visit)
			}
		} else {
			ok = inspect(v.Message(), visit)
		}
		return ok
	})
	return ok
}
