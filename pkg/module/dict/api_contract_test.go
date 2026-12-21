package dict_test

import (
	"encoding/json"
	"testing"

	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/stretchr/testify/require"
)

// Exercise the documentation's standard actions against an isolated namespace.
func TestDocumentedAPI(t *testing.T) {
	type M = map[string]any
	ns := "doc_" + global.GenerateIDStr()
	filters := []M{{"column": "namespace", "operator": "=", "value": ns}}
	post := func(op string, body M) M {
		t.Helper()
		w := http_tes.PerformRequest("POST", "/dict/"+op, map[string]string{http_tes.HeaderAuthorization: http_tes.LoginToken, "Content-Type": "application/json"}, body)
		var r struct {
			Success bool
			Result  M
			Message string
		}
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &r))
		require.True(t, r.Success, "%s HTTP %d %.130s", op, w.Code, r.Message)
		require.Equal(t, 200, w.Code)
		return r.Result
	}
	t.Cleanup(func() { post("delete_by_filters", M{"filters": filters}) })
	post("create", M{"data": []M{{"namespace": ns, "category": "demo", "name": "note", "code": "a"}, {"namespace": ns, "category": "demo", "name": "memo", "code": "b"}}})
	require.EqualValues(t, 2, post("count", M{"filters": filters})["total"])
	query := func() M {
		return post("query", M{"filters": filters, "columns": []string{"id", "name", "updated_at"}, "order_by": []M{{"column": "id", "asc": true}}, "auto_count": true})["data"].([]any)[0].(M)
	}
	row := query()
	detail := post("detail/"+row["id"].(string), M{})
	require.Len(t, detail["data"], 1)
	for _, tc := range []struct {
		f M
		n int
	}{
		{M{"column": "code", "operator": "in", "value": []string{"a", "b"}}, 2},
		{M{"column": "name", "operator": "like", "value": "%ot%"}, 1},
		{M{"column": "name", "operator": "is not", "value": nil}, 2},
		{M{"filters": []M{{"column": "code", "operator": "=", "value": "a"}, {"logical_operator": "or", "column": "code", "operator": "=", "value": "b"}}}, 2},
		{M{"expr": M{"expr": "lower(?)", "vars": []M{{"type": "column", "value": "name"}}}, "operator": "=", "value": "memo"}, 1},
	} {
		require.EqualValues(t, tc.n, post("count", M{"filters": append(filters, tc.f)})["total"])
	}
	w := http_tes.PerformRequest("POST", "/dict/query", nil, M{})
	require.Equal(t, 401, w.Code)
	agg := post("aggregate", M{"filters": filters, "group_columns": []string{"category"}, "aggregate_columns": []M{{"column": "id", "agg_func": "count", "alias": "items"}}})
	require.Len(t, agg["data"], 1)
	require.EqualValues(t, 2, agg["data"].([]any)[0].(M)["items"])
	partition := post("partition", M{"filters": filters, "columns": []string{"id", "category"}, "partition_columns": []M{{"columns": []string{"category"}, "agg_column": "id", "agg_func": "count", "alias": "items"}}})
	require.Len(t, partition["data"], 2)
	updated := post("update", M{"data": []M{{"id": row["id"], "updated_at": row["updated_at"], "name": "edited"}}})
	require.Len(t, updated["data"].(M)["success_data"], 1)
	batch := post("update_by_filters", M{"filters": filters, "data": M{"remark": "checked"}})
	require.EqualValues(t, 2, batch["rows_affected"])
	row = query()
	post("delete", M{"data": []M{{"id": row["id"], "updated_at": row["updated_at"]}}})
	require.EqualValues(t, 1, post("count", M{"filters": filters})["total"])
}
