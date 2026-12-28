//go:build integration

package menu_srv_test

import (
	"encoding/json"
	"testing"

	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/module/menu"
	"github.com/stretchr/testify/require"
)

func TestBlankMenuHTTP(t *testing.T) {
	type obj = map[string]any
	call := func(path string, body obj, success bool) json.RawMessage {
		t.Helper()
		w := http_tes.PerformRequest("POST", "/menu/"+path, map[string]string{"Authorization": http_tes.LoginToken, "Content-Type": "application/json"}, body)
		var resp struct {
			Success bool
			Message string
			Result  struct{ Data json.RawMessage }
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp), path)
		require.Equal(t, success, resp.Success, "%s %d %s", path, w.Code, resp.Message)
		if !success {
			require.Contains(t, resp.Message, "url")
		}
		return resp.Result.Data
	}
	ns := "blank_" + global.GenerateIDStr()
	filters := []obj{{"column": "namespace", "operator": "=", "value": ns}}
	query := func(path string, body obj) []menu.Menu {
		t.Helper()
		var rows []menu.Menu
		if data := call(path, body, true); len(data) > 0 {
			require.NoError(t, json.Unmarshal(data, &rows))
		}
		return rows
	}
	t.Cleanup(func() { call("delete_by_filters", obj{"filters": filters}, true) })
	id := global.GenerateIDStr()
	page := obj{"namespace": ns, "name": "page", "type": "page", "id": id}
	link := obj{"namespace": ns, "name": "link", "parent_id": id, "type": "blank", "id": global.GenerateIDStr()}
	create := obj{"data": []obj{page, link}}
	call("create", create, false)
	require.Empty(t, query("list", obj{"filters": filters}))
	link["url"] = "/reports"
	call("create", create, true)
	tree := func() menu.Menu {
		t.Helper()
		for _, m := range query("my_menu", obj{"with_tree": true}) {
			if m.ID == id {
				require.Len(t, m.Children, 1)
				return *m.Children[0]
			}
		}
		t.Fatal("missing menu")
		return menu.Menu{}
	}
	m := tree()
	require.Equal(t, "/reports", m.Url)
	require.Equal(t, menu.Blank, m.Type)
	rows := query("list", obj{"filters": filters})
	require.Len(t, rows, 2)
	for _, row := range rows {
		if row.ID == m.ID {
			require.Equal(t, m.Url, row.Url)
		}
	}
	detail := func() menu.Menu {
		t.Helper()
		rows := query("detail/"+m.ID, obj{})
		require.Len(t, rows, 1)
		return rows[0]
	}
	require.Equal(t, m.Url, detail().Url)
	call("create", obj{"data": []obj{{"namespace": ns, "id": m.ID, "name": "conflict", "type": "page", "url": "data:text/html,x"}}, "conflict": obj{"columns": []string{"id"}, "do_updates": []string{"url"}}}, false)
	require.Equal(t, m.Url, detail().Url)
	patch := obj{"id": m.ID, "updated_at": m.UpdatedAt, "url": "javascript:alert(1)"}
	call("update", obj{"data": []obj{patch}}, false)
	call("update_by_filters", obj{"filters": filters, "data": obj{"url": "//bad.example"}}, false)
	require.Equal(t, m.Url, detail().Url)
	patch["url"] = "https://example.org/report"
	call("update", obj{"data": []obj{patch}}, true)
	require.Equal(t, patch["url"], tree().Url)
}
