package customsql

import (
	"encoding/json"
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/core/controller"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/template"
	"github.com/gin-gonic/gin"
	"io"
	"net/http"
	"sort"
	"time"
)

func (b *server) handle(op string) gin.HandlerFunc {
	return func(c *gin.Context) {
		s, e := b.open(ctx.GetContext(c))
		var data any
		if e == nil {
			data, e = b.dispatch(c, s, op)
		}
		if c.Writer.Written() {
			return
		}
		if e != nil {
			status := 400
			if e == denied {
				status = 403
			} else if e == limited {
				status = 429
			} else if e != invalid {
				status = 500
			}
			controller.Fail(c, status, safe(e), nil)
			return
		}

		controller.Success(c, data)
	}
}
func (b *server) dispatch(c *gin.Context, s *session, op string) (out any, err error) {
	start := time.Now()
	a := ExecutionLog{Action: op}
	switch op {
	case "query", "debug", "execute", "export", "download":
		defer func() { s.record(a, start, err) }()
	}
	if !s.permit(op) {
		return nil, denied
	}
	var body *Request
	dec := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20))
	dec.DisallowUnknownFields()
	dec.UseNumber()
	if dec.Decode(&body) != nil || body == nil || dec.Decode(new(any)) != io.EOF {
		return nil, invalid
	}
	r := *body
	if (op == "execute" || op == "debug" || op == "export" && (r.Code != "" || r.ID != "")) && r.SQL != "" {
		return nil, invalid
	}
	switch op {
	case "tables":
		ct := ctx.GetContext(c)
		models, e := visibleTemplates(ct)
		if e != nil {
			return nil, failed
		}
		names := make([]string, 0, len(models))
		for name := range models {
			names = append(names, name)
		}
		sort.Strings(names)
		items := []gin.H{}
		for _, name := range names {
			m := models[name]
			if ok, err := template.HasTablePermission(ct, []string{name}, auth.Read); err == nil && ok {
				fields := []gin.H{}
				for _, f := range m.Table.Fields {
					fields = append(fields, gin.H{"name": f.Name, "type": f.Type, "title": f.Title})
				}
				items = append(items, gin.H{"name": name, "title": m.Title, "fields": fields})
			}
		}
		return items, nil
	case "progress", "download":
		return b.getJob(c, s, r.ID, op == "download")
	case "query", "debug", "execute", "export":
		source := op
		if op == "export" {
			source = "query"
			if r.ID != "" || r.Code != "" {
				source = "execute"
			}
			if !s.permit(source) {
				return nil, denied
			}
		}
		if err := c.Request.Context().Err(); err != nil {
			return nil, err
		}
		q, e := s.prepare(source, r)
		if err := c.Request.Context().Err(); err != nil {
			return nil, err
		}
		a.QueryID = q.id
		a.Code = q.code
		a.Version = q.version
		if e != nil {
			return nil, e
		}
		if op == "export" {
			return b.submit(ctx.GetContext(c).Clone(), s, q, source)
		}
		result, e := b.run(c.Request.Context(), s, q, r.Page, &a)
		a.Rows = len(result.Rows)
		return result, e
	default:
		return s.catalog(op, r)
	}
}
