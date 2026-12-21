package drive_test

import (
	"testing"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/filter"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/migrate"
	"github.com/davycun/eta/pkg/core/service"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/app"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/drive"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/davycun/eta/pkg/module/user/user2dept"
	"github.com/davycun/eta/pkg/module/user/user2role"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func appContext(t *testing.T) (*ctx.Context, *gorm.DB) {
	t.Helper()
	ap, err := app.LoadDefaultApp(global.GetLocalGorm())
	require.NoError(t, err)
	db, err := global.LoadGormSetAppId(ap.ID, ap.GetDatabase())
	require.NoError(t, err)
	c := &ctx.Context{}
	c.SetContextUserId(global.GenerateIDStr())
	c.SetContextAppId(ap.ID)
	c.SetAppGorm(db)
	c.SetContextGorm(db)
	require.NoError(t, migrate.NewMigrator(db, c).Migrate(&drive.Drive{}))
	return c, db
}

func setup(t *testing.T) (*ctx.Context, *gorm.DB) {
	t.Helper()
	c, db := appContext(t)
	tx := db.Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { require.NoError(t, tx.Rollback().Error) })
	c.SetContextGorm(tx)
	c.SetAppGorm(tx)
	return c, tx
}

func folder(t *testing.T, db *gorm.DB, parent string) drive.Drive {
	t.Helper()
	d := drive.Drive{ParentID: parent, Name: global.GenerateIDStr(), Type: drive.Folder}
	require.NoError(t, db.Create(&d).Error)
	return d
}
func grant(t *testing.T, db *gorm.DB, id, subject, kind string, bits auth.Type) {
	t.Helper()
	g := auth.Auth2Role{FromTable: constants.TableDrive, AuthTable: constants.TableDrive, ToTable: kind, AuthType: bits}
	g.FromId = id
	g.ToId = subject
	require.NoError(t, db.Create(&g).Error)
}

func TestFrameworkQueryScope(t *testing.T) {
	c, db := setup(t)
	ec, ok := iface.GetEntityConfigByTableName(constants.TableDrive)
	require.True(t, ok)
	a, b := folder(t, db, ""), folder(t, db, "")
	uid := c.GetContextUserId()
	grant(t, db, a.ID, uid, constants.TableUser, auth.Read)
	grant(t, db, b.ID, global.GenerateIDStr(), constants.TableUser, auth.Read)
	t.Cleanup(func() { auth.DelUserRoleCache(uid); auth.DelAuth2RoleCache(dorm.GetDbSchema(db), uid) })
	direct, err := auth.BuildJoinAuth2RoleFilter(db, constants.TableDrive, constants.TableDrive, uid, auth.Read)
	require.NoError(t, err)
	require.NotEmpty(t, direct)
	for _, tc := range []struct {
		name          string
		scope, direct []filter.Filter
		want          []string
	}{
		{"scope", []filter.Filter{{Column: "id", Operator: filter.Eq, Value: a.ID}}, nil, []string{a.ID}},
		{"direct", nil, direct, []string{a.ID}},
		{"intersection", []filter.Filter{{Column: "id", Operator: filter.Eq, Value: b.ID}}, direct, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := dto.Param{}
			p.Columns = []string{"id"}
			p.Filters = []filter.Filter{{Column: "id", Operator: filter.IN, Value: []string{a.ID, b.ID}}}
			p.AuthFilters = tc.scope
			p.Auth2RoleFilters = tc.direct
			list, count, err := service.BuildParamSql(db, &p, &ec)
			require.NoError(t, err)
			var rows []drive.Drive
			require.NoError(t, db.Raw(list).Scan(&rows).Error)
			var ids []string
			for _, row := range rows {
				ids = append(ids, row.ID)
			}
			require.ElementsMatch(t, tc.want, ids)
			var total int64
			require.NoError(t, db.Raw(count).Scan(&total).Error)
			require.EqualValues(t, len(tc.want), total)
		})
	}
}

func logical(t *testing.T, db *gorm.DB, parent, name string) drive.Drive {
	t.Helper()
	id := global.GenerateIDStr()
	d := drive.Drive{ParentID: parent, Type: drive.File, Name: name, FileID: &id}
	require.NoError(t, db.Create(&d).Error)
	return d
}

func TestInheritanceAndScope(t *testing.T) {
	c, db := setup(t)
	uid := c.GetContextUserId()
	root := folder(t, db, "")
	mid := folder(t, db, root.ID)
	a, b := logical(t, db, mid.ID, "a"), logical(t, db, mid.ID, "b")
	ids := []string{a.ID, b.ID}
	require.ErrorIs(t, drive.CheckFilePermission(c, ids), drive.ErrDenied)
	role, dept := global.GenerateIDStr(), global.GenerateIDStr()
	r := user2role.User2Role{}
	r.FromId, r.ToId = uid, role
	dep := user2dept.User2Dept{}
	dep.FromId, dep.ToId = uid, dept
	require.NoError(t, db.Create(&r).Error)
	require.NoError(t, db.Create(&dep).Error)
	grant(t, db, root.ID, role, constants.TableRole, auth.Read)
	require.ErrorIs(t, drive.CheckFilePermission(c, ids), drive.ErrDenied)
	grant(t, db, mid.ID, dept, constants.TableDept, auth.Usage)
	require.NoError(t, drive.CheckFilePermission(c, ids))
	require.NoError(t, db.Delete(&dep).Error)
	require.ErrorIs(t, drive.CheckFilePermission(c, ids), drive.ErrDenied)
	require.NoError(t, db.Model(&mid).Update("inherit_auth", false).Error)
	grant(t, db, mid.ID, uid, constants.TableUser, auth.Usage)
	require.ErrorIs(t, drive.CheckFilePermission(c, ids), drive.ErrDenied)
	grant(t, db, a.ID, uid, constants.TableUser, auth.Read)
	require.NoError(t, drive.CheckFilePermission(c, ids[:1]))
	require.ErrorIs(t, drive.CheckFilePermission(c, ids), drive.ErrDenied)
	pm := auth.Permission{TbName: constants.TableDrive, Name: global.GenerateIDStr(), Type: auth.PermissionFilter, Filters: filter.Filters{{Column: "id", Operator: filter.Eq, Value: b.ID}}}
	require.NoError(t, db.Create(&pm).Error)
	g := auth.Auth2Role{FromTable: constants.TablePermission, AuthTable: constants.TableDrive, ToTable: constants.TableUser, AuthType: auth.Read}
	g.FromId, g.ToId = pm.ID, uid
	require.NoError(t, db.Create(&g).Error)
	require.ErrorIs(t, drive.CheckFilePermission(c, ids[:1]), drive.ErrDenied)
	require.ErrorIs(t, drive.CheckFilePermission(c, ids[1:]), drive.ErrDenied)
	grant(t, db, b.ID, uid, constants.TableUser, auth.Read)
	require.NoError(t, drive.CheckFilePermission(c, ids[1:]))
	c.SetContextIsManager(true)
	require.NoError(t, drive.CheckFilePermission(c, ids))
	require.ErrorIs(t, drive.CheckFilePermission(c, []string{root.ID}), drive.ErrDenied)
	c.SetContextAppId(global.GenerateIDStr())
	require.ErrorIs(t, drive.CheckFilePermission(c, ids), drive.ErrDenied)
}

func TestDirectory(t *testing.T) {
	c, db := setup(t)
	uid := c.GetContextUserId()
	root := folder(t, db, "")
	src, dst := folder(t, db, root.ID), folder(t, db, root.ID)
	_, err := drive.CreateFolder(c, dst.ID, "合同.pdf")
	require.ErrorIs(t, err, drive.ErrDenied)
	grant(t, db, dst.ID, uid, constants.TableUser, auth.Create)
	first, err := drive.CreateFolder(c, dst.ID, "合同.pdf")
	require.NoError(t, err)
	second, err := drive.CreateFolder(c, dst.ID, "合同.pdf")
	require.NoError(t, err)
	require.Equal(t, "合同.pdf (2)", second.Name)
	a := logical(t, db, src.ID, "合同.pdf")
	b := logical(t, db, src.ID, "b")
	grant(t, db, a.ID, uid, constants.TableUser, auth.Edit|auth.Create)
	move := drive.Patch{ParentID: &dst.ID}
	require.ErrorIs(t, drive.Update(c, []string{a.ID}, nil, move), drive.ErrDenied)
	off := false
	require.ErrorIs(t, drive.Update(c, []string{a.ID}, nil, drive.Patch{InheritAuth: &off}), drive.ErrDenied)
	name := "x"
	require.ErrorIs(t, drive.Update(c, []string{a.ID, b.ID}, nil, drive.Patch{Name: &name}), drive.ErrDenied)
	var row drive.Drive
	require.NoError(t, db.Take(&row, "id = ?", a.ID).Error)
	require.Equal(t, a.Name, row.Name)
	grant(t, db, src.ID, uid, constants.TableUser, auth.Edit)
	require.NoError(t, drive.Update(c, []string{a.ID}, map[string]int64{a.ID: a.UpdatedAt}, move))
	require.NoError(t, db.Take(&row, "id = ?", a.ID).Error)
	require.Equal(t, "合同 (2).pdf", row.Name)
	require.Equal(t, dst.ID, row.ParentID)
	require.Error(t, drive.Update(c, []string{a.ID}, map[string]int64{a.ID: a.UpdatedAt}, drive.Patch{Name: &name}))
	grant(t, db, dst.ID, global.GenerateIDStr(), constants.TableUser, auth.Read)
	grant(t, db, b.ID, uid, constants.TableUser, auth.Create)
	require.ErrorIs(t, drive.Update(c, []string{b.ID}, nil, move), drive.ErrDenied)
	c.SetContextIsManager(true)
	require.ErrorIs(t, drive.Update(c, []string{dst.ID}, nil, drive.Patch{ParentID: &first.ID}), drive.ErrInvalid)
	require.NoError(t, drive.Update(c, []string{b.ID}, nil, drive.Patch{InheritAuth: &off, ParentID: &dst.ID}))
	require.NoError(t, db.Take(&b, "id = ?", b.ID).Error)
	require.False(t, *b.InheritAuth)
}

func TestNoGenericTransaction(t *testing.T) {
	for _, key := range []string{"eta_drive", constants.TableDrive, "eta_file", "eta_file_upload", "eta_file_upload_record"} {
		t.Run(key, func(t *testing.T) {
			w := http_tes.PerformRequest("POST", "/integration/transaction", map[string]string{http_tes.HeaderAuthorization: http_tes.LoginToken, "Content-Type": "application/json"},
				`{"items":[{"command":"create","entity_code":"`+key+`","param":{"data":[]}}]}`)
			require.Contains(t, w.Body.String(), `"code":"403"`)
		})
	}
}

func TestUpdateByFilters(t *testing.T) {
	c, db := setup(t)
	root := folder(t, db, "")
	a, b := logical(t, db, root.ID, "a"), logical(t, db, root.ID, "b")
	grant(t, db, a.ID, c.GetContextUserId(), constants.TableUser, auth.Edit)
	sel := drive.Selection{ParentID: root.ID, Type: drive.File}
	name := "文件.txt"
	p := drive.Patch{Name: &name}
	require.ErrorIs(t, drive.UpdateByFilters(c, drive.Selection{}, p), drive.ErrInvalid)
	require.ErrorIs(t, drive.UpdateByFilters(c, sel, p), drive.ErrDenied)
	var names []string
	list := func() []string {
		require.NoError(t, db.Model(&drive.Drive{}).Where("parent_id = ?", root.ID).Pluck("name", &names).Error)
		return names
	}
	require.ElementsMatch(t, []string{"a", "b"}, list())
	grant(t, db, b.ID, c.GetContextUserId(), constants.TableUser, auth.Edit)
	require.NoError(t, drive.UpdateByFilters(c, sel, p))
	require.ElementsMatch(t, []string{name, "文件 (2).txt"}, list())
}

func TestIssueRejectsInvalidReference(t *testing.T) {
	c, db := setup(t)
	parent := folder(t, db, "")
	broken := drive.Drive{Type: drive.File, Name: "missing", ParentID: parent.ID}
	require.NoError(t, db.Create(&broken).Error)
	for _, id := range []string{parent.ID, broken.ID, "", global.GenerateIDStr()} {
		a, err := drive.IssueAccessURL(c, id, file.Download, file.Auto)
		require.ErrorIs(t, err, drive.ErrDenied)
		require.Empty(t, a.URL)
	}
	d := logical(t, db, parent.ID, "other")
	c.SetContextAppId(global.GenerateIDStr())
	_, err := drive.IssueAccessURL(c, d.ID, file.Preview, file.Proxy)
	require.ErrorIs(t, err, drive.ErrDenied)
}
