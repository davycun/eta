package customsql

import "time"

type Request struct {
	Actor  string     `json:"actor"`
	Since  *time.Time `json:"since"`
	Status string     `json:"status"`
	Page
	Definition
	ID      string         `json:"id"`
	Code    string         `json:"code"`
	Name    string         `json:"name"`
	Parent  string         `json:"parent"`
	Note    string         `json:"note"`
	Version int            `json:"version"`
	Params  map[string]any `json:"params"`
}
type Page struct {
	Number int  `json:"page_num"`
	Size   int  `json:"page_size"`
	Count  bool `json:"count"`
}
type Result struct {
	Page
	Columns []string `json:"columns"`
	Rows    [][]any  `json:"rows"`
	Total   *int64   `json:"total,omitempty"`
}
