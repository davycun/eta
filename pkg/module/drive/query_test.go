package drive_test

import (
	"encoding/json"
	"testing"

	"github.com/davycun/eta/pkg/common/dorm/filter"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/drive"
	"github.com/davycun/eta/pkg/module/optlog"
	"github.com/davycun/eta/pkg/module/user/user2dept"
	"github.com/davycun/eta/pkg/module/user/user2role"
	"github.com/stretchr/testify/require"
)

func TestPersonalAndShared(t *testing.T) {
	c, db := setup(t)
	home, err := drive.List(c, drive.Query{View: drive.Personal})
	require.NoError(t, err)
	require.NotEmpty(t, home.ParentID)
	require.Zero(t, home.Total)
	again, err := drive.List(c, drive.Query{View: drive.Personal})
	require.NoError(t, err)
	require.Equal(t, home, again)
	var grants []auth.Auth2Role
	require.NoError(t, db.Where("from_id = ?", home.ParentID).Find(&grants).Error)
	require.Len(t, grants, 1)
	require.Equal(t, auth.Admin, grants[0].AuthType)
	own, err := drive.List(c, drive.Query{View: drive.Shared})
	require.NoError(t, err)
	require.Zero(t, own.Total)
	guest := c.Clone()
	guest.SetContextUserId(global.GenerateIDStr())
	other, err := drive.List(guest, drive.Query{View: drive.Personal})
	require.NoError(t, err)
	require.NotEqual(t, home.ParentID, other.ParentID)
	sub, err := drive.CreateFolder(c, home.ParentID, "资料")
	require.NoError(t, err)
	a := logical(t, db, sub.ID, "a")
	b := logical(t, db, sub.ID, "b")
	grant(t, db, a.ID, guest.GetContextUserId(), constants.TableUser, auth.Read)
	grant(t, db, b.ID, guest.GetContextUserId(), constants.TableUser, auth.Usage)
	shared, err := drive.List(guest, drive.Query{View: drive.Shared})
	require.NoError(t, err)
	require.EqualValues(t, 1, shared.Total)
	require.Len(t, shared.Data, 1)
	require.Equal(t, a.ID, shared.Data[0].ID)
	raw, err := json.Marshal(shared)
	require.NoError(t, err)
	for _, private := range []string{sub.ID, b.ID, *a.FileID, "parent_id", "file_id"} {
		require.NotContains(t, string(raw), private)
	}
	_, err = drive.List(guest, drive.Query{View: drive.Children, ParentID: sub.ID})
	require.ErrorIs(t, err, drive.ErrDenied)
	_, err = drive.List(guest, drive.Query{View: drive.Children, ParentID: a.ID})
	require.ErrorIs(t, err, drive.ErrInvalid)
}

func TestVisiblePage(t *testing.T) {
	c, db := setup(t)
	home, err := drive.List(c, drive.Query{View: drive.Personal})
	require.NoError(t, err)
	hidden := logical(t, db, home.ParentID, "a")
	one := logical(t, db, home.ParentID, "b%_!")
	two := logical(t, db, home.ParentID, "c")
	require.NoError(t, db.Model(&drive.Drive{}).Where("id IN ?", []string{hidden.ID, two.ID}).Update("inherit_auth", false).Error)
	grant(t, db, two.ID, c.GetContextUserId(), constants.TableUser, auth.Read)
	q := drive.Query{View: drive.Personal, PageSize: 1}
	for i, id := range []string{one.ID, two.ID} {
		q.PageNum = i + 1
		page, e := drive.List(c, q)
		require.NoError(t, e)
		require.EqualValues(t, 2, page.Total)
		require.Len(t, page.Data, 1)
		require.Equal(t, id, page.Data[0].ID)
	}
	q.PageNum = 1
	q.Keyword = "%_!"
	page, err := drive.List(c, q)
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	require.Equal(t, one.ID, page.Data[0].ID)
	pm := auth.Permission{TbName: constants.TableDrive, Name: global.GenerateIDStr(), Type: auth.PermissionFilter, Filters: filter.Filters{{Column: "id", Operator: filter.IN, Value: []string{home.ParentID, two.ID}}}}
	require.NoError(t, db.Create(&pm).Error)
	g := auth.Auth2Role{FromTable: constants.TablePermission, AuthTable: constants.TableDrive, ToTable: constants.TableUser, AuthType: auth.Read}
	g.FromId, g.ToId = pm.ID, c.GetContextUserId()
	require.NoError(t, db.Create(&g).Error)
	q.Keyword = ""
	page, err = drive.List(c, q)
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	require.Len(t, page.Data, 1)
	require.Equal(t, two.ID, page.Data[0].ID)
}

func TestTeamAndManagerLog(t *testing.T) {
	c, db := setup(t)
	_, err := drive.CreateTeamRoot(c, "资料")
	require.ErrorIs(t, err, drive.ErrDenied)
	home, err := drive.List(c, drive.Query{View: drive.Personal})
	require.NoError(t, err)
	f := logical(t, db, home.ParentID, "private")
	manager := c.Clone()
	manager.SetContextUserId(global.GenerateIDStr())
	manager.SetContextIsManager(true)
	team, err := drive.CreateTeamRoot(manager, global.GenerateIDStr())
	require.NoError(t, err)
	query := drive.Query{View: drive.Team, Keyword: team.Name}
	page, err := drive.List(c, query)
	require.NoError(t, err)
	require.Zero(t, page.Total)
	grant(t, db, team.ID, c.GetContextUserId(), constants.TableUser, auth.Read)
	page, err = drive.List(c, query)
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	require.Equal(t, team.ID, page.Data[0].ID)
	page, err = drive.List(manager, drive.Query{View: drive.Children, ParentID: home.ParentID})
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	_, err = drive.List(manager, drive.Query{View: drive.Children, ParentID: f.ID})
	require.ErrorIs(t, err, drive.ErrInvalid)
	var logs []optlog.OptLog
	require.NoError(t, db.Where("opt_user_id = ? AND opt_target = ?", manager.GetContextUserId(), f.ID).Find(&logs).Error)
	require.Len(t, logs, 2)
	require.ElementsMatch(t, []string{"failure", "success"}, []string{logs[0].RsStatus, logs[1].RsStatus})
	for _, l := range logs {
		require.Equal(t, "drive.list.children", l.OptType)
		require.Empty(t, l.ReqUri)
		require.Empty(t, l.OptContent)
	}
	manager.SetContextAppId(global.GenerateIDStr())
	_, err = drive.List(manager, query)
	require.ErrorIs(t, err, drive.ErrDenied)
}

func TestConcurrentPersonalRoot(t *testing.T) {
	c, db := appContext(t)
	uid := c.GetContextUserId()
	t.Cleanup(func() {
		require.NoError(t, db.Where("to_table = ? AND to_id = ? AND from_table = ?", constants.TableUser, uid, constants.TableDrive).Delete(&auth.Auth2Role{}).Error)
		require.NoError(t, db.Where("creator_id = ? AND parent_id = ?", uid, "").Delete(&drive.Drive{}).Error)
	})
	type result struct {
		page drive.Page
		err  error
	}
	const n = 6
	results := make(chan result, n)
	ready := make(chan struct{})
	for range n {
		go func() {
			<-ready
			p, e := drive.List(c.Clone(), drive.Query{View: drive.Personal})
			results <- result{p, e}
		}()
	}
	close(ready)
	var id string
	for range n {
		r := <-results
		if id == "" {
			id = r.page.ParentID
		}
		if r.err != nil || id == "" || id != r.page.ParentID {
			t.Errorf("unexpected root %q, error %v", r.page.ParentID, r.err)
		}
	}
	var count int64
	require.NoError(t, db.Model(&auth.Auth2Role{}).Where("to_id = ? AND from_table = ?", uid, constants.TableDrive).Count(&count).Error)
	require.EqualValues(t, 1, count)
}

func TestQueryValidation(t *testing.T) {
	c, _ := setup(t)
	for _, q := range []drive.Query{{}, {View: drive.Children}, {View: drive.Team, ParentID: "x"}, {View: drive.Personal, PageNum: -1}, {View: drive.Shared, PageSize: 201}} {
		_, err := drive.List(c, q)
		require.ErrorIs(t, err, drive.ErrInvalid)
	}
}

func TestTeamMembership(t *testing.T) {
	c, db := setup(t)
	uid := c.GetContextUserId()
	team := folder(t, db, "")
	r := user2role.User2Role{}
	r.FromId, r.ToId = uid, global.GenerateIDStr()
	dep := user2dept.User2Dept{}
	dep.FromId, dep.ToId = uid, global.GenerateIDStr()
	require.NoError(t, db.Create(&r).Error)
	require.NoError(t, db.Create(&dep).Error)
	grant(t, db, team.ID, r.ToId, constants.TableRole, auth.Read)
	grant(t, db, team.ID, dep.ToId, constants.TableDept, auth.Read)
	list := func(view string, total int) {
		t.Helper()
		p, err := drive.List(c, drive.Query{View: view, Keyword: team.Name})
		require.NoError(t, err)
		require.EqualValues(t, total, p.Total)
		require.Len(t, p.Data, total)
	}
	list(drive.Team, 1)
	list(drive.Shared, 0)
	require.NoError(t, db.Delete(&r).Error)
	list(drive.Team, 1)
	require.NoError(t, db.Delete(&dep).Error)
	list(drive.Team, 0)
	_, err := drive.List(c, drive.Query{View: drive.Children, ParentID: team.ID})
	require.ErrorIs(t, err, drive.ErrDenied)
}

func TestManagerAuditWrites(t *testing.T) {
	c, db := setup(t)
	home, err := drive.List(c, drive.Query{View: drive.Personal})
	require.NoError(t, err)
	c.SetContextUserId(global.GenerateIDStr())
	c.SetContextIsManager(true)
	d, err := drive.CreateFolder(c, home.ParentID, "private")
	require.NoError(t, err)
	name := "new"
	require.NoError(t, drive.Update(c, []string{d.ID}, nil, drive.Patch{Name: &name}))
	name = "../bad"
	require.ErrorIs(t, drive.Update(c, []string{d.ID}, nil, drive.Patch{Name: &name}), drive.ErrInvalid)
	f := logical(t, db, d.ID, "a")
	require.NoError(t, drive.CheckFilePermission(c, []string{f.ID}))
	var logs []optlog.OptLog
	require.NoError(t, db.Where("opt_user_id = ? AND opt_target IN ?", c.GetContextUserId(), []string{d.ID, f.ID}).Find(&logs).Error)
	var actions []string
	for _, l := range logs {
		actions = append(actions, l.OptType+" "+l.RsStatus)
	}
	require.ElementsMatch(t, []string{"drive.create success", "drive.update success", "drive.update failure", "drive.select success"}, actions)
}
