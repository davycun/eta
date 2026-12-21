package drive_test

import (
	"crypto/rand"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/authorize/role"
	"github.com/davycun/eta/pkg/module/drive"
	"github.com/davycun/eta/pkg/module/user"
	"github.com/davycun/eta/pkg/module/user/user2app"
	"github.com/stretchr/testify/require"
)

func TestDriveRoutes(t *testing.T) {
	_, db := appContext(t)
	headers := map[string]string{"Content-Type": "application/json", http_tes.HeaderAuthorization: http_tes.LoginToken, constants.HeaderAppId: global.GenerateIDStr()}
	type obj = map[string]any
	post := func(route string, body any, status int) drive.Page {
		t.Helper()
		w := http_tes.PerformRequest("POST", "/drive/"+route, headers, body)
		require.Equal(t, status, w.Code, "%s: %.180s", route, w.Body.String())
		var res struct {
			Success bool
			Result  drive.Page
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		require.Equal(t, status == 200, res.Success)
		return res.Result
	}
	for _, path := range []string{"query", "create", "update", "update_by_filters", "grant", "revoke", "copy", "delete", "delete_by_filters"} {
		w := http_tes.PerformRequest("POST", "/drive/"+path, nil, obj{})
		require.Equal(t, 401, w.Code)
	}
	root := folder(t, db, "")
	r := role.Role{Name: global.GenerateIDStr(), Namespace: global.GenerateIDStr()}
	require.NoError(t, db.Create(&r).Error)
	t.Cleanup(func() {
		require.NoError(t, db.Where("from_table = ? AND to_id = ?", constants.TableDrive, r.ID).Delete(&auth.Auth2Role{}).Error)
		require.NoError(t, db.Delete(&r).Error)
		require.NoError(t, db.Where("id = ? OR parent_id = ?", root.ID, root.ID).Delete(&drive.Drive{}).Error)
	})
	create := obj{"data": []obj{{"type": 1, "name": "合同", "parent_id": root.ID}}}
	a := post("create", create, 200).Data[0]
	b := post("create", create, 200).Data[0]
	require.Equal(t, "合同 (2)", b.Name)
	query := obj{"view": "children", "parent_id": root.ID}
	require.EqualValues(t, 2, post("query", query, 200).Total)
	post("create", obj{"data": []obj{{"parent_id": root.ID, "type": 1, "name": "x", "file_id": "x"}}}, 400)
	post("query", `{"view":"team"} {}`, 400)
	patch := func(x drive.Entry, key string, val any) obj {
		return obj{"id": x.ID, "updated_at": x.UpdatedAt, key: val}
	}
	post("update", obj{"data": []obj{patch(a, "file_id", "x")}}, 400)
	post("update", obj{"data": []obj{patch(a, "parent_id", b.ID), patch(b, "parent_id", a.ID)}}, 400)
	require.EqualValues(t, 2, post("query", query, 200).Total)
	post("update", obj{"data": []obj{patch(a, "name", "新名称"), patch(b, "inherit_auth", false)}}, 200)
	post("update", obj{"data": []obj{patch(a, "name", "旧版本")}}, 409)
	filters := []obj{{"column": "parent_id", "operator": "=", "value": root.ID}}
	post("update_by_filters", obj{"filters": filters, "data": obj{"type": 2}}, 400)
	post("update_by_filters", obj{"filters": []obj{}, "data": obj{"name": "x"}}, 400)
	post("update_by_filters", obj{"filters": filters, "data": obj{"name": "统一名称"}}, 200)
	query["keyword"] = "统一名称"
	require.EqualValues(t, 2, post("query", query, 200).Total)
	grant := obj{"id": root.ID, "to_table": constants.TableRole, "to_id": r.ID, "auth_type": 17}
	post("grant", grant, 200)
	var n int64
	count := func() int64 {
		require.NoError(t, db.Model(&auth.Auth2Role{}).Where("from_id = ? AND to_id = ?", root.ID, r.ID).Count(&n).Error)
		return n
	}
	require.EqualValues(t, 1, count())
	delete(grant, "auth_type")
	post("revoke", grant, 200)
	require.Zero(t, count())
	post("copy", obj{"id": a.ID, "parent_id": root.ID}, 403)
	post("copy", obj{"id": a.ID, "parent_id": root.ID, "file_id": "fake"}, 400)
	physical := global.GenerateIDStr()
	src := drive.Drive{Type: drive.File, Name: "合同.pdf", ParentID: root.ID, FileID: &physical}
	require.NoError(t, db.Create(&src).Error)
	copied := post("copy", obj{"id": src.ID, "parent_id": root.ID}, 200)
	require.Len(t, copied.Data, 1)
	require.Equal(t, "合同 (2).pdf", copied.Data[0].Name)
	require.NotEqual(t, src.ID, copied.Data[0].ID)
	item := copied.Data[0]
	del := obj{"data": []obj{{"id": item.ID, "updated_at": item.UpdatedAt}}}
	post("delete", obj{"data": []obj{{"id": item.ID}}}, 400)
	post("delete", del, 200)
	post("delete", del, 403)
	post("delete_by_filters", obj{"filters": []obj{}}, 400)
	sub := post("create", create, 200).Data[0]
	t.Cleanup(func() { require.NoError(t, db.Where("parent_id = ?", sub.ID).Delete(&drive.Drive{}).Error) })
	post("create", obj{"data": []obj{{"parent_id": sub.ID, "name": "child", "type": 1}}}, 200)
	post("delete_by_filters", obj{"filters": filters}, 409)
	post("delete_by_filters", obj{"filters": filters, "recursive": "true"}, 400)
	post("delete_by_filters", obj{"filters": filters, "recursive": true}, 200)
	require.Zero(t, post("query", obj{"view": "children", "parent_id": root.ID}, 200).Total)
}

func TestDriveOrdinaryUser(t *testing.T) {
	c, db := appContext(t)
	local := global.GetLocalGorm()
	u := user.NewTestData()
	u.Password = ""
	require.NoError(t, local.Create(&u).Error)
	t.Cleanup(func() {
		user.DelUserCache(u.ID)
		require.NoError(t, local.Delete(&u).Error)
	})
	membership := user2app.User2App{}
	membership.FromId, membership.ToId = u.ID, c.GetContextAppId()
	require.NoError(t, local.Create(&membership).Error)
	t.Cleanup(func() { require.NoError(t, local.Delete(&membership).Error) })
	token := rand.Text()
	require.NoError(t, user.StoreToken(user.TokenInfo{UserId: u.ID, AppId: c.GetContextAppId(), Token: token, ExpiredAt: time.Now().Add(time.Minute)}))
	t.Cleanup(func() { require.NoError(t, user.DelUserToken(token)) })
	root := folder(t, db, "")
	a, b := folder(t, db, root.ID), folder(t, db, root.ID)
	t.Cleanup(func() {
		require.NoError(t, db.Where("from_table = ? AND to_id = ?", constants.TableDrive, u.ID).Delete(&auth.Auth2Role{}).Error)
		require.NoError(t, db.Where("id IN ?", []string{a.ID, b.ID, root.ID}).Delete(&drive.Drive{}).Error)
	})
	c.SetContextIsManager(true)
	to := drive.Subject{Table: constants.TableUser, ID: u.ID}
	require.NoError(t, drive.Grant(c, a.ID, to, auth.Read|auth.Edit))
	type obj = map[string]any
	post := func(path string, body obj, status int) string {
		t.Helper()
		w := http_tes.PerformRequest("POST", "/drive/"+path, map[string]string{"Content-Type": "application/json", http_tes.HeaderAuthorization: token}, body)
		require.Equal(t, status, w.Code, "%s: %.160s", path, w.Body.String())
		return w.Body.String()
	}
	post("delete", obj{"data": []obj{{"id": a.ID, "updated_at": a.UpdatedAt}}}, 403)
	post("upload/init", obj{"parent_id": a.ID, "name": "a.txt", "size": 1, "sha256": strings.Repeat("0", 64)}, 403)
	post("upload/complete", obj{"parent_id": a.ID, "task_id": "unknown"}, 403)
	post("access", obj{"id": b.ID, "purpose": "download"}, 403)
	post("access", obj{"id": a.ID, "purpose": "download", "file_id": "x"}, 400)
	shared := post("query", obj{"view": "shared"}, 200)
	require.Contains(t, shared, a.ID)
	require.NotContains(t, shared, root.ID)
	post("query", obj{"view": "children", "parent_id": root.ID}, 403)
	post("grant", obj{"id": a.ID, "to_table": constants.TableUser, "to_id": u.ID, "auth_type": 31}, 403)
	post("create", obj{"data": []obj{{"name": "team", "type": 1}}}, 403)
	post("update", obj{"data": []obj{{"id": a.ID, "updated_at": a.UpdatedAt, "inherit_auth": false}}}, 403)
	post("update_by_filters", obj{"filters": []obj{{"column": "parent_id", "operator": "=", "value": root.ID}}, "data": obj{"name": "changed"}}, 403)
	var cur drive.Drive
	require.NoError(t, db.Take(&cur, "id = ?", a.ID).Error)
	require.Equal(t, a.Name, cur.Name)
	require.NoError(t, drive.Revoke(c, a.ID, to))
	require.NotContains(t, post("query", obj{"view": "shared"}, 200), a.ID)
}
