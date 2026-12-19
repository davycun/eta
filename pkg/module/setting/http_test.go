package setting_test

import (
	"crypto/rand"
	"testing"

	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type settingRow struct {
	ID        string         `json:"id"`
	UpdatedAt int64          `json:"updated_at"`
	Namespace string         `json:"namespace"`
	Category  string         `json:"category"`
	Name      string         `json:"name"`
	Content   map[string]any `json:"content"`
}

func settingRequest(t *testing.T, path string, body any) []settingRow {
	t.Helper()
	var response struct {
		Result struct {
			Data []settingRow `json:"data"`
		} `json:"result"`
	}
	hc := http_tes.HttpCase{
		Path:    "/setting/" + path,
		Headers: map[string]string{"Content-Type": "application/json"},
		Body:    body,
		ValidateFunc: []http_tes.ValidateFunc{func(t *testing.T, r *http_tes.Response) {
			require.True(t, r.Resp.Success, r.Resp.Message)
			if path == "delete" {
				result, ok := r.Resp.Result.(map[string]any)
				require.True(t, ok)
				require.EqualValues(t, 1, result["rows_affected"])
			}
		}},
	}
	if path == "create" || path == "query" {
		hc.ResponseDest = &response
	}
	http_tes.Call(t, hc)
	return response.Result.Data
}

func TestCRUD(t *testing.T) {
	for _, tc := range []struct {
		method          string
		explicitColumns bool
	}{
		{"update", false},
		{"update", true},
		{"update_by_filters", false},
		{"update_by_filters", true},
	} {
		testName := tc.method
		if tc.explicitColumns {
			testName += "_with_columns"
		}
		t.Run(testName, func(t *testing.T) {
			name := "unit_test_" + rand.Text()
			const namespace = "unit_test_ns"
			const category = "unit_test_category"
			created := settingRequest(t, "create", map[string]any{"data": []settingRow{{
				Namespace: namespace, Category: category, Name: name,
				Content: map[string]any{"field1": "before"},
			}}})
			require.Len(t, created, 1)
			id := created[0].ID
			require.NotEmpty(t, id)
			filters := []map[string]string{{"column": "id", "operator": "=", "value": id}}
			query := func() []settingRow { return settingRequest(t, "query", map[string]any{"filters": filters}) }
			t.Cleanup(func() {
				rows := query()
				require.Len(t, rows, 1)
				settingRequest(t, "delete", map[string]any{"data": []map[string]any{{"id": id, "updated_at": rows[0].UpdatedAt}}})
				require.Empty(t, query())
			})

			change := map[string]any{
				"namespace": "changed_ns", "category": "changed_category", "name": name + "_changed",
				"content": map[string]any{"field1": "after"},
			}
			request := map[string]any{}
			if tc.explicitColumns {
				request["columns"] = []string{"namespace", "category", "name", "content"}
			}
			if tc.method == "update" {
				change["id"] = id
				change["updated_at"] = created[0].UpdatedAt
				request["data"] = []map[string]any{change}
			} else {
				request["filters"] = filters
				request["data"] = change
			}
			settingRequest(t, tc.method, request)
			rows := query()
			require.Len(t, rows, 1)
			assert.Equal(t, namespace, rows[0].Namespace)
			assert.Equal(t, name, rows[0].Name)
			assert.Equal(t, category, rows[0].Category)
			assert.Equal(t, "after", rows[0].Content["field1"])
		})
	}
}
