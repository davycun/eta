//go:build cgo

package customsql

import (
	"context"
	"fmt"
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/service"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/xuri/excelize/v2"
	"os"
	"path/filepath"
	"time"
)

type job struct {
	app, user, dept, source, id, path string
	tables                            []string
	task                              entity.DataTask
}

func (j *job) allowed(s *session) bool {
	if s.app != j.app || s.user != j.user || s.system["dept_id"] != j.dept || !s.permit("export") || !s.permit(j.source) || !s.allow(j.tables) {
		return false
	}
	if j.id != "" {
		_, e := s.find(Request{ID: j.id}, auth.Usage, false)
		return e == nil
	}
	return true
}
func (b *server) submit(ct *ctx.Context, s *session, q prepared, source string) (any, error) {
	id := uuid.NewString()
	j := &job{app: s.app, user: s.user, dept: ct.GetContextCurrentDeptId(), source: source, id: q.id, tables: q.tables}
	j.task.ID = id
	j.task.Status = entity.DataTaskProcessing
	b.mu.Lock()
	if len(b.jobs) >= 32 {
		b.mu.Unlock()
		return nil, limited
	}
	b.jobs[id] = j
	b.mu.Unlock()
	go func() {
		start := time.Now()
		a := ExecutionLog{Action: "export_result", QueryID: q.id, Code: q.code, Version: q.version}
		dir, e := os.MkdirTemp("", "eta-report-*")
		path := filepath.Join(dir, "report.xlsx")
		if e == nil {
			fresh, err := b.open(ct)
			if err != nil || !j.allowed(fresh) {
				e = denied
			} else {
				e = exportBook(fresh, q.statement, path, &a)
			}
		}
		b.mu.Lock()
		if e != nil {
			j.task.Status = entity.DataTaskFailed
			if dir != "" {
				os.RemoveAll(dir)
			}
		} else {
			j.task.Status = entity.DataTaskFinished
			j.task.Total = int64(a.Rows)
			j.path = path
		}
		b.mu.Unlock()
		time.AfterFunc(time.Hour, func() {
			b.mu.Lock()
			delete(b.jobs, id)
			b.mu.Unlock()
			if dir != "" {
				os.RemoveAll(dir)
			}
		})
		s.record(a, start, e)
	}()
	return gin.H{"id": id}, nil
}
func exportBook(s *session, q statement, path string, a *ExecutionLog) error {
	db, e := s.db.DB()
	if e != nil {
		return failed
	}
	return service.WriteExportBook(path, func(w *excelize.StreamWriter) error {
		n := 0
		_, e := read(context.Background(), db, q, Page{}, func(row []any) error {
			n++
			for i, v := range row {
				if v != nil {
					cell := fmt.Sprint(v)
					if len([]rune(cell)) > 32767 {
						return limited
					}
					row[i] = cell
				}
			}
			if err := w.SetRow(fmt.Sprintf("A%d", n), row); err != nil {
				return failed
			}
			if n%1000 == 0 && !s.allow(q.tables) {
				return denied
			}
			return nil
		})
		a.Rows = max(0, n-1)
		return e
	})
}
func (b *server) getJob(c *gin.Context, s *session, id string, download bool) (any, error) {
	b.mu.Lock()
	p := b.jobs[id]
	if p == nil {
		b.mu.Unlock()
		return nil, denied
	}
	j := *p
	b.mu.Unlock()
	if !j.allowed(s) {
		return nil, denied
	}
	if !download {
		return gin.H{"id": id, "status": j.task.Status, "total": j.task.Total}, nil
	}
	if j.path == "" {
		return nil, invalid
	}
	c.FileAttachment(j.path, "report.xlsx")
	return nil, nil
}
