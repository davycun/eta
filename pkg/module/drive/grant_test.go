package drive_test

import (
	"testing"

	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/authorize/role"
	"github.com/davycun/eta/pkg/module/drive"
	"github.com/davycun/eta/pkg/module/optlog"
	"github.com/davycun/eta/pkg/module/user/user2role"
	"github.com/stretchr/testify/require"
)

func TestGrantLifecycle(t *testing.T) {
	c, db := setup(t)
	home, err := drive.List(c, drive.Query{View: drive.Personal})
	require.NoError(t, err)
	f := logical(t, db, home.ParentID, "a")
	r := role.Role{Name: global.GenerateIDStr(), Namespace: global.GenerateIDStr()}
	require.NoError(t, db.Create(&r).Error)
	guest := c.Clone()
	guest.SetContextUserId(global.GenerateIDStr())
	rel := user2role.User2Role{}
	rel.FromId, rel.ToId = guest.GetContextUserId(), r.ID
	require.NoError(t, db.Create(&rel).Error)
	to := drive.Subject{Table: constants.TableRole, ID: r.ID}
	ids := []string{f.ID}
	require.ErrorIs(t, drive.Grant(guest, f.ID, to, auth.Admin), drive.ErrDenied)
	require.ErrorIs(t, drive.Grant(c, f.ID, to, 32), drive.ErrInvalid)
	require.ErrorIs(t, drive.Grant(c, f.ID, drive.Subject{Table: constants.TableUser, ID: global.GenerateIDStr()}, auth.Read), drive.ErrInvalid)
	require.ErrorIs(t, drive.Revoke(c, home.ParentID, drive.Subject{Table: constants.TableUser, ID: c.GetContextUserId()}), drive.ErrDenied)
	for range 2 {
		require.NoError(t, drive.Grant(c, f.ID, to, auth.UsageWithRead))
	}
	require.NoError(t, drive.CheckFilePermission(guest, ids))
	require.ErrorIs(t, drive.Revoke(guest, f.ID, to), drive.ErrDenied)
	require.NoError(t, drive.Grant(c, f.ID, to, auth.Read))
	require.ErrorIs(t, drive.CheckFilePermission(guest, ids), drive.ErrDenied)
	require.NoError(t, drive.Grant(c, home.ParentID, to, auth.Read))
	require.NoError(t, drive.Grant(c, f.ID, to, auth.Usage))
	require.NoError(t, drive.CheckFilePermission(guest, ids))
	for range 2 {
		require.NoError(t, drive.Revoke(c, f.ID, to))
	}
	require.ErrorIs(t, drive.CheckFilePermission(guest, ids), drive.ErrDenied)
	page, err := drive.List(guest, drive.Query{View: drive.Children, ParentID: home.ParentID})
	require.NoError(t, err)
	require.EqualValues(t, 1, page.Total)
	var logs []optlog.OptLog
	require.NoError(t, db.Where("opt_target = ? AND opt_type = ? AND opt_user_id = ?", f.ID, "drive.revoke", guest.GetContextUserId()).Find(&logs).Error)
	require.Len(t, logs, 1)
	require.Equal(t, "failure", logs[0].RsStatus)
	require.Contains(t, logs[0].OptContent, r.ID)
	require.NoError(t, db.Where("opt_target = ? AND opt_type = ? AND opt_user_id = ?", f.ID, "drive.grant", c.GetContextUserId()).Find(&logs).Error)
	var statuses []string
	for _, l := range logs {
		statuses = append(statuses, l.RsStatus)
	}
	require.ElementsMatch(t, []string{"failure", "success", "success", "success", "success"}, statuses)
}

func TestGenericGrantGuard(t *testing.T) {
	_, db := appContext(t)
	id := global.GenerateIDStr()
	g := auth.Auth2Role{FromTable: constants.TableDrive, AuthTable: constants.TableDrive, ToTable: constants.TableUser, AuthType: auth.Read}
	g.FromId, g.ToId = id, global.GenerateIDStr()
	require.NoError(t, db.Create(&g).Error)
	t.Cleanup(func() { require.NoError(t, db.Where("from_id = ?", id).Delete(&auth.Auth2Role{}).Error) })
	forged := g
	forged.ID = global.GenerateIDStr()
	forged.ToId = global.GenerateIDStr()
	filters := []any{map[string]any{"column": "id", "operator": "=", "value": g.ID}}
	patch := map[string]any{"id": g.ID, "updated_at": g.UpdatedAt, "auth_type": 31}
	for _, tc := range []struct {
		path string
		body any
	}{
		{"create", map[string]any{"data": []any{forged}}},
		{"update", map[string]any{"data": []any{patch}}},
		{"update_by_filters", map[string]any{"filters": filters, "data": map[string]any{"auth_type": 31}}},
		{"delete", map[string]any{"data": []any{patch}}},
		{"delete_by_filters", map[string]any{"filters": filters}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := http_tes.PerformRequest("POST", "/auth2role/"+tc.path, map[string]string{http_tes.HeaderAuthorization: http_tes.LoginToken, "Content-Type": "application/json"}, tc.body)
			require.Contains(t, w.Body.String(), `"code":"403"`)
		})
	}
	ordinary := forged
	ordinary.ID = global.GenerateIDStr()
	ordinary.FromTable, ordinary.AuthTable = constants.TableMenu, constants.TableMenu
	headers := map[string]string{http_tes.HeaderAuthorization: http_tes.LoginToken, "Content-Type": "application/json"}
	w := http_tes.PerformRequest("POST", "/auth2role/create", headers, map[string]any{"data": []any{ordinary, forged}})
	require.Contains(t, w.Body.String(), `"code":"403"`)
	w = http_tes.PerformRequest("POST", "/integration/transaction", headers, map[string]any{"order": true, "items": []any{map[string]any{"command": "create", "entity_code": "eta_auth2role", "param": map[string]any{"data": []any{forged}}}}})
	require.Contains(t, w.Body.String(), `"code":"403"`)
	var rows []auth.Auth2Role
	require.NoError(t, db.Where("from_id = ?", id).Find(&rows).Error)
	require.Len(t, rows, 1)
	require.Equal(t, auth.Read, rows[0].AuthType)
}
