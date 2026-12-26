//go:build cgo

package customsql

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var slots = make(chan struct{}, 8)
var failed = errors.New("查询执行失败")

const maxBytes = 8 << 20

func (p Page) normalize() (Page, int, error) {
	if p.Size == 0 {
		p.Size = 1000
	}
	if p.Number == 0 {
		p.Number = 1
	}
	p.Size = min(p.Size, 10000)
	if p.Size < 1 || p.Number < 1 || p.Number-1 > int(^uint(0)>>1)/p.Size {
		return p, 0, invalid
	}
	return p, (p.Number - 1) * p.Size, nil
}

// read 使用同一只读快照完成计数与取数。导出在同一游标中流式读取。
func read(parent context.Context, db *sql.DB, q statement, page Page, emit func([]any) error) (Result, error) {
	var result Result
	select {
	case slots <- struct{}{}:
		defer func() { <-slots }()
	default:
		return result, limited
	}
	p, offset, e := page.normalize()
	if e != nil {
		return result, e
	}
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	tx, e := db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if e != nil {
		return result, failed
	}
	defer tx.Rollback()
	for _, cmd := range []string{"SET LOCAL search_path = pg_catalog, pg_temp", "SET LOCAL statement_timeout = '30s'", "SET LOCAL lock_timeout = '3s'"} {
		if _, e = tx.ExecContext(ctx, cmd); e != nil {
			return result, failed
		}
	}
	base := " FROM (" + q.text + ") AS eta_result"
	if p.Count && emit == nil {
		var n int64
		if e = tx.QueryRowContext(ctx, "SELECT count(*)"+base, q.args...).Scan(&n); e != nil {
			return result, failed
		}
		result.Total = &n
	}
	limit := p.Size
	if emit != nil {
		limit = 100001
		offset = 0
	}
	rows, e := tx.QueryContext(ctx, "SELECT *"+base+fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset), q.args...)
	if e != nil {
		return Result{}, failed
	}
	defer rows.Close()
	result.Columns, e = rows.Columns()
	if e != nil {
		return Result{}, failed
	}
	result.Page = p
	result.Rows = [][]any{}
	if emit != nil {
		header := make([]any, len(result.Columns))
		for i, n := range result.Columns {
			header[i] = n
		}
		if e = emit(header); e != nil {
			return Result{}, e
		}
	}
	size, n := 0, 0
	for rows.Next() {
		n++
		if n > 100000 {
			return Result{}, limited
		}
		vals := make([]any, len(result.Columns))
		ptrs := make([]any, len(vals))
		for i := range ptrs {
			ptrs[i] = &vals[i]
		}
		if rows.Scan(ptrs...) != nil {
			return Result{}, failed
		}
		for i, v := range vals {
			switch x := v.(type) {
			case []byte:
				vals[i] = string(x)
			case int64:
				if x > 9007199254740991 || x < -9007199254740991 {
					vals[i] = fmt.Sprint(x)
				}
			}
		}
		buf, e := json.Marshal(vals)
		if e != nil {
			return Result{}, failed
		}
		size += len(buf) + 1
		if emit != nil {
			if size > 64<<20 {
				return Result{}, limited
			}
			if e = emit(vals); e != nil {
				return Result{}, e
			}
		} else {
			if size > maxBytes {
				return Result{}, limited
			}
			result.Rows = append(result.Rows, vals)
		}
	}
	if rows.Err() != nil || ctx.Err() != nil {
		return Result{}, failed
	}
	if emit == nil {
		b, e := json.Marshal(result)
		if e != nil || len(b) > maxBytes {
			return Result{}, limited
		}
	}
	return result, nil
}
