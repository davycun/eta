package customsql

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/menu"
	"github.com/davycun/eta/pkg/module/template"
	"gorm.io/gorm"
)

type session struct {
	plans             *planCache
	authorize         func([]string) (string, bool)
	db                *gorm.DB
	schema, app, user string
	system            map[string]any
	grants            map[string]auth.Type
	allow             func([]string) bool
	permit            func(string) bool
}

type entry struct {
	data  Result
	until time.Time
}

type server struct {
	plans *planCache
	mu    sync.Mutex
	cache map[[32]byte]entry
	jobs  map[string]*job
}

func access(ct *ctx.Context, op string) bool {
	if ct.GetContextIsManager() {
		return true
	}
	menus, e := menu.LoadMenuByUserId(ct)
	if e != nil {
		return false
	}
	for _, m := range menus {
		if m.Api.AllowsSQL("/sql/" + op) {
			return true
		}
	}
	return false
}

func (b *server) open(ct *ctx.Context) (*session, error) {
	db := ct.GetAppGorm()
	if db == nil || ct.GetContextUserId() == "" || ct.GetContextAppId() == "" || db.Dialector.Name() != "postgres" {
		return nil, denied
	}
	s := &session{db: db, schema: dorm.GetDbSchema(db), app: ct.GetContextAppId(), user: ct.GetContextUserId(), grants: map[string]auth.Type{}}
	if !identifier.MatchString(s.schema) || strings.HasPrefix(s.schema, "pg_") || s.schema == "information_schema" {
		return nil, denied
	}
	s.plans = b.plans
	s.authorize = func(names []string) (string, bool) { return checkTables(ct, names, true) }
	s.permit = func(op string) bool { return access(ct, op) }
	s.allow = func(names []string) bool {
		_, ok := checkTables(ct, names, false)
		return ok
	}
	edges, e := auth.FetchUserAuth2RoleAll(db, resource, s.user, resource)
	if e != nil {
		return nil, denied
	}
	for _, edge := range edges {
		s.grants[edge.FromId] |= edge.AuthType
	}
	ids, e := auth.LoadUserAllRoleIds(db, s.user)
	if e != nil {
		return nil, denied
	}
	roles := make([]any, len(ids))
	for i, v := range ids {
		roles[i] = v
	}
	now := time.Now()
	s.system = map[string]any{"user_id": s.user, "app_id": s.app, "dept_id": ct.GetContextCurrentDeptId(), "role_ids": roles, "now": now, "today": now.Format("2006-01-02")}
	return s, nil
}

type prepared struct {
	statement
	def      Definition
	id, code string
	version  int
}

func (s *session) prepare(op string, r Request) (prepared, error) {
	var out prepared
	def := r.Definition
	if op == "execute" || op == "debug" {
		mode := auth.Usage
		if op == "debug" {
			mode = auth.Edit
		}
		d, e := s.find(r, mode, false)
		if e != nil {
			return out, e
		}
		out.id = d.ID
		out.code = d.Code
		if op == "execute" {
			v, e := s.version(d.ID, d.Version)
			if e != nil {
				return out, e
			}
			def = v.Snapshot
			out.version = v.Version
		} else {
			def = d.Draft
		}
	}
	for _, name := range def.Required {
		if r.Params[name] == nil {
			return out, invalid
		}
	}
	var q statement
	var e error
	if op == "execute" && s.plans != nil {
		pool, err := s.db.DB()
		if err != nil {
			return out, failed
		}
		q, e = s.published(planKey{pool, s.app, s.schema, out.id, def.SQL, out.version}, r.Params)
	} else {
		q, e = compile(def.SQL, s.schema, r.Params, s.system, false)
		if e == nil && !s.allow(q.tables) {
			e = denied
		}
	}
	if e != nil {
		return out, e
	}
	out.statement = q
	out.def = def
	return out, nil
}

func (b *server) run(c context.Context, s *session, q prepared, p Page, a *ExecutionLog) (Result, error) {
	var key [32]byte
	cacheable := q.version > 0 && q.def.TTL > 0 && !strings.Contains(q.def.SQL, "ctx.now")
	if cacheable {
		raw, e := json.Marshal([]any{s.app, s.schema, s.user, s.system["dept_id"], s.system["role_ids"], q.id, q.version, q.text, q.args, p})
		if e != nil {
			return Result{}, invalid
		}
		key = sha256.Sum256(raw)
		b.mu.Lock()
		v := b.cache[key]
		b.mu.Unlock()
		if time.Now().Before(v.until) {
			a.Hit = true
			return v.data, nil
		}
	}
	db, e := s.db.DB()
	if e != nil {
		return Result{}, failed
	}
	data, e := read(c, db, q.statement, p, nil)
	if cacheable && e == nil {
		b.mu.Lock()
		defer b.mu.Unlock()
		if len(b.cache) >= 16 {
			for k := range b.cache {
				delete(b.cache, k)
				break
			}
		}
		b.cache[key] = entry{data, time.Now().Add(time.Duration(q.def.TTL) * time.Second)}
	}
	return data, e
}

func safe(e error) string {
	switch e {
	case nil:
		return "ok"
	case invalid, denied, limited:
		return e.Error()
	default:
		return failed.Error()
	}
}

func (s *session) record(a ExecutionLog, start time.Time, e error) {
	a.BaseEntity = s.base()
	a.App = s.app

	a.Millis = time.Since(start).Milliseconds()
	a.Status = safe(e)
	s.table(constants.TableSQLLog).Create(&a)
	s.table(constants.TableSQLLog).Where("created_at < ?", time.Now().Add(-30*24*time.Hour)).Delete(&ExecutionLog{})
}

// 联调期间公共函数仍为占位，先按当前 APP 的就绪模板和资源授权限制来源。
// 正式 Template 实现接入后由其统一处理物理名匹配及授权。
func checkTables(ct *ctx.Context, names []string, track bool) (string, bool) {
	if len(names) == 0 {
		return "", false
	}
	ok, e := template.HasTablePermission(ct, names, auth.Read)
	if e != nil || !ok {
		return "", false
	}
	var tracked []string
	if track && len(names) <= 32 {
		tracked = names
	}
	models, e := loadTemplates(ct, tracked)
	if e != nil && len(tracked) > 0 {
		// 元数据读取异常时重新执行完整授权，禁止复用。
		models, e = visibleTemplates(ct)
	}
	if e != nil {
		return "", false
	}
	var revision strings.Builder
	for _, name := range names {
		model, found := models[name]
		if !found {
			return "", false
		}
		if model.Revision != "" {
			revision.WriteString(model.Revision)
			revision.WriteByte(';')
		}
	}
	return revision.String(), true
}

type visibleModel struct {
	template.Template
	Revision string
}

func visibleTemplates(ct *ctx.Context) (map[string]visibleModel, error) {
	return loadTemplates(ct, nil)
}

func loadTemplates(ct *ctx.Context, names []string) (map[string]visibleModel, error) {
	db, uid := ct.GetAppGorm(), ct.GetContextUserId()
	var models []visibleModel
	query := dorm.Table(db, constants.TableTemplate)
	const fields = `id,creator_id,code,"table",status,title`
	if len(names) > 0 {
		query = query.Select(fields+`, xmin::text||':'||id||':'||`+catalogRevision+` AS revision`, dorm.GetDbSchema(db), names, len(names))
	} else {
		query = query.Select(fields)
	}
	if e := query.Find(&models).Error; e != nil {
		return nil, e
	}
	grants, e := auth.FetchUserAuth2Role(db, constants.TableTemplate, uid, constants.TableTemplate, auth.Read)
	if e != nil {
		return nil, e
	}
	readable := map[string]bool{}
	for _, g := range grants {
		readable[g.FromId] = true
	}
	seen := map[string]bool{}
	result := map[string]visibleModel{}
	for _, m := range models {
		name := m.GetTableName()
		if seen[name] {
			delete(result, name)
			continue
		}
		seen[name] = true
		if m.Status == template.Ready && (m.CreatorId == uid || readable[m.ID]) {
			result[name] = m
		}
	}
	return result, nil
}
