//go:build cgo

package customsql

import pg "github.com/pganalyze/pg_query_go/v6"

func scanSQL(src string) (*pg.ScanResult, error) {
	v, e := pg.Scan(src)
	if e != nil {
		return nil, invalid
	}
	return v, nil
}

func parseSQL(src string) (*pg.ParseResult, error) {
	v, e := pg.Parse(src)
	if e != nil {
		return nil, invalid
	}
	return v, nil
}

func deparseSQL(tree *pg.ParseResult) (string, error) {
	v, e := pg.Deparse(tree)
	if e != nil {
		return "", invalid
	}
	return v, nil
}
