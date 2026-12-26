package menu

import "testing"

func TestSQLMenu(t *testing.T) {
	rules := ApiList{{Uri: "/sql/query", Method: "POST"}}
	if !rules.AllowsSQL("/sql/query") || rules.AllowsSQL("/sql/query_more") || rules.AllowsSQL("/sql/publish") {
		t.Fatal("SQL route must match only granted operation")
	}
}
