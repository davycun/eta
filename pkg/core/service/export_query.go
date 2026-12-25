package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/dorm/filter"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/eta/constants"
)

type ExportColumn struct {
	Field string `json:"field"`
	Name  string `json:"name,omitempty"`
}

type ExportInput struct {
	Filters []filter.Filter `json:"filters,omitempty"`
	Order   []dorm.OrderBy  `json:"order_by,omitempty"`
	Name    string          `json:"export_name,omitempty"`
	Fields  []ExportColumn  `json:"export_fields,omitempty"`
}

type ExportRequest struct {
	ExportInput
	Route, Code string
	NewQuery    func() iface.Service
}

var errExport = errors.New("导出数据不可用")

func validFilters(fs []filter.Filter, allowed map[string]bool, depth int) bool {
	if depth > 16 {
		return false
	}
	for _, f := range fs {
		if !slices.Contains([]string{"", "and", "or"}, strings.ToLower(f.LogicalOperator)) || f.Expr.Expr != "" {
			return false
		}
		if len(f.Filters) > 0 {
			if f.Column != "" || f.Operator != "" || f.Value != nil || !validFilters(f.Filters, allowed, depth+1) {
				return false
			}
			continue
		}
		if !allowed[f.Column] || f.Operator == "" || !filter.ValidateOperator(f.Operator) {
			return false
		}
		op := strings.ToLower(strings.TrimSpace(f.Operator))
		switch v := f.Value.(type) {
		case []any:
			if len(v) == 0 || (op != "in" && op != "not in") {
				return false
			}
			for _, x := range v {
				switch x.(type) {
				case string, float64, bool, json.Number:
				default:
					return false
				}
			}
		case nil:
			if op != "is" && op != "is not" {
				return false
			}
		case string, float64, bool, json.Number:
			if op == "in" || op == "not in" {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func (q *ExportInput) prepare(ec *iface.EntityConfig, limit int) error {
	if ec == nil || ec.DisableApi || ec.LocatedAll() || ec.GetTableName() == constants.TableDataTask || ec.GetTableName() == constants.TableExportArtifact {
		return errExport
	}
	for _, m := range []iface.Method{iface.MethodExport, iface.MethodQuery} {
		if slices.Contains(ec.DisableMethod, m) || len(ec.EnableMethod) > 0 && !slices.Contains(ec.EnableMethod, m) {
			return errExport
		}
	}
	if q.Name == "" {
		q.Name = "导出"
	}
	if len(q.Name) > 180 || strings.ContainsAny(q.Name, "/\\:") || strings.IndexFunc(q.Name, unicode.IsControl) >= 0 {
		return errExport
	}
	allowed := map[string]bool{}
	defaults := entity.GetDefaultColumns(ec.NewEntityPointer())
	useDefaults := len(q.Fields) == 0
	for _, f := range reflect.VisibleFields(ec.GetEntityType()) {
		k, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		g := f.Tag.Get("gorm")
		if !f.IsExported() || k == "" || k == "-" || strings.HasPrefix(g, "-") || strings.Contains(g, "->:false") || !filter.ValidateColumnName(k) {
			continue
		}
		lower := strings.ToLower(k)
		if strings.Contains(lower, "password") || strings.Contains(lower, "secret") || strings.Contains(lower, "token") || strings.Contains(lower, "private_key") || slices.Contains([]string{"meta_info", "ra_content", "etl_extra", "field_updater", "field_updater_ids"}, k) {
			continue
		}
		t := f.Type
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t.Kind() == reflect.Slice || t.Kind() == reflect.Map || t.Kind() == reflect.Array || t.Name() == "Json" || t.Kind() == reflect.Struct && !reflect.PointerTo(t).Implements(reflect.TypeFor[json.Marshaler]()) {
			continue
		}
		allowed[k] = true
		if useDefaults && k != "id" && !slices.Contains(defaults, "*") && !slices.Contains(defaults, k) {
			continue
		}
		if useDefaults {
			if _, base := reflect.TypeOf(entity.BaseEntity{}).FieldByName(f.Name); base && k != "id" && k != "remark" {
				continue
			}
			q.Fields = append(q.Fields, ExportColumn{Field: k})
		}
	}
	if len(q.Fields) == 0 || len(q.Fields) > limit || !allowed["id"] || !validFilters(q.Filters, allowed, 0) {
		return errExport
	}
	seen := map[string]bool{}
	for i, col := range q.Fields {
		if !allowed[col.Field] || seen[col.Field] || utf8.RuneCountInString(col.Name) > 255 {
			return errExport
		}
		seen[col.Field] = true
		if col.Name == "" {
			q.Fields[i].Name = col.Field
		}
	}
	hasID := false
	for _, o := range q.Order {
		if !allowed[o.Column] {
			return errExport
		}
		hasID = hasID || o.Column == "id"
	}
	if !hasID {
		q.Order = append(q.Order, dorm.OrderBy{Column: "id", Asc: true})
	}
	return nil
}

// Each call owns its parameters because hooks can rewrite filters and projection.
func (q ExportRequest) query(page, size int) (dto.Result, error) {
	var p dto.Param
	var r dto.Result
	raw, err := json.Marshal(q.Filters)
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err != nil || dec.Decode(&p.Filters) != nil {
		return r, errExport
	}
	p.OrderBy = slices.Clone(q.Order)
	p.Extra = dto.DefaultParamExtra()
	p.OnlyCount = page == 0
	p.PageNum = max(page, 1)
	p.PageSize = size
	for _, col := range q.Fields {
		p.Columns = append(p.Columns, col.Field)
	}
	if !slices.Contains(p.Columns, "id") {
		p.Columns = append(p.Columns, "id")
	}
	err = q.NewQuery().Query(&p, &r)
	return r, err
}

func (q ExportRequest) rows(page, size int) ([][]string, error) {
	result, err := q.query(page, size)
	if err != nil {
		return nil, err
	}
	// Use the public JSON representation after Query hooks and masking.
	data, err := json.Marshal(result.Data)
	if err != nil {
		return nil, err
	}
	var list []map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err = dec.Decode(&list); err != nil {
		return nil, err
	}
	rows := make([][]string, len(list))
	for i, obj := range list {
		id, ok := obj["id"].(string)
		if !ok || id == "" {
			return nil, errExport
		}
		row := []string{id}
		for _, col := range q.Fields {
			var value string
			switch v := obj[col.Field].(type) {
			case nil:
			case string:
				value = v
			case json.Number:
				value = v.String()
			case bool:
				if v {
					value = "true"
				} else {
					value = "false"
				}
			default:
				return nil, errExport
			}
			if utf8.RuneCountInString(value) > 32767 {
				return nil, errExport
			}
			row = append(row, value)
		}
		rows[i] = row
	}
	return rows, nil
}
