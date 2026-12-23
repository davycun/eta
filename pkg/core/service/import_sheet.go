package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"

	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/xuri/excelize/v2"
)

type importRow struct {
	number int
	values []string
}
type importSheet struct {
	columns []string
	types   map[string]reflect.Type
	book    *excelize.File
	total   int64
}

func (s *importSheet) checkHeader(t reflect.Type) error {
	s.types = make(map[string]reflect.Type)
	var required []string
	for _, f := range reflect.VisibleFields(t) {
		key, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		gorm := f.Tag.Get("gorm")
		if !f.IsExported() || key == "" || key == "-" || strings.HasPrefix(gorm, "-") || strings.Contains(gorm, "->") || strings.Contains(gorm, "<-:update") || strings.Contains(gorm, "<-:false") {
			continue
		}
		if _, base := reflect.TypeOf(entity.BaseEntity{}).FieldByName(f.Name); base && key != "remark" && key != "extra" {
			continue
		}
		typ := f.Type
		for typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		s.types[key] = typ
		if slices.Contains(strings.Split(f.Tag.Get("binding"), ","), "required") {
			required = append(required, key)
		}
	}
	seen := map[string]bool{}
	for i, key := range s.columns {
		if key == "" || seen[key] || s.types[key] == nil {
			return fmt.Errorf("表头第 %d 列为空、重复或不属于目标表可新增字段", i+1)
		}
		seen[key] = true
	}
	for _, key := range required {
		if !seen[key] {
			return fmt.Errorf("表头缺少必填字段 %s", key)
		}
	}
	return nil
}

func readImportSheet(src io.Reader, t reflect.Type) (importSheet, error) {
	var sheet importSheet
	const maxFile = 10 << 20
	data, err := io.ReadAll(io.LimitReader(src, maxFile+1))
	if err != nil || len(data) > maxFile {
		return sheet, errors.New("无法读取文件或文件超过 10 MiB")
	}
	book, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{UnzipSizeLimit: 64 << 20, UnzipXMLSizeLimit: 8 << 20})
	if err != nil {
		return sheet, errors.New("无法打开 XLSX 文件")
	}
	sheet.book = book
	// 预检并计数，保证文件结构错误在写入前返回。异步阶段重新打开行迭代器。
	err = sheet.scan(func(row importRow) error {
		if row.number == 1 {
			sheet.columns = row.values
			if len(sheet.columns) == 0 {
				return errors.New("首行缺少表头")
			}
			return sheet.checkHeader(t)
		}
		sheet.total++
		return nil
	})
	if err == nil && sheet.total == 0 {
		err = errors.New("工作表无有效数据")
	}
	if err != nil {
		book.Close()
	}
	return sheet, err
}

func (s *importSheet) scan(visit func(importRow) error) error {
	rows, err := s.book.Rows(s.book.GetSheetName(0))
	if err != nil {
		return errors.New("无法读取首张工作表")
	}
	defer rows.Close()
	size := 0
	for n := 1; rows.Next(); n++ {
		values, err := rows.Columns(excelize.Options{RawCellValue: true})
		if err != nil {
			return errors.New("读取工作表行失败")
		}
		if n > maxImportRows+1 || len(values) > 256 {
			return errors.New("工作表超过 10000 行数据或 256 列")
		}
		for _, v := range values {
			size += len(v)
		}
		if size > 32<<20 {
			return errors.New("单元格内容超过 32 MiB")
		}
		if n > 1 {
			if len(values) > len(s.columns) {
				return fmt.Errorf("第 %d 行数据列超出表头", n)
			}
			if !slices.ContainsFunc(values, func(v string) bool { return strings.TrimSpace(v) != "" }) {
				continue
			}
		}
		if err := visit(importRow{n, values}); err != nil {
			return err
		}
	}
	return rows.Error()
}

func (s importSheet) bind(values []string, dst any) string {
	row := make(map[string]any, len(values))
	for i, v := range values {
		if v == "" {
			continue
		}
		key := s.columns[i]
		typ := s.types[key]
		switch {
		case typ.Kind() == reflect.String || typ == reflect.TypeOf(ctype.String{}) || typ == reflect.TypeOf(ctype.Text{}) || typ == reflect.TypeOf(ctype.LocalTime{}):
			row[key] = v
		case typ.Kind() == reflect.Bool || typ == reflect.TypeOf(ctype.Boolean{}):
			switch strings.ToLower(v) {
			case "true", "1":
				row[key] = true
			case "false", "0":
				row[key] = false
			default:
				return key + " 布尔值无效"
			}
		default:
			if !json.Valid([]byte(v)) || v == "null" {
				return key + " 格式错误"
			}
			row[key] = json.RawMessage(v)
		}
	}
	data, err := json.Marshal([]map[string]any{row})
	if err != nil || json.Unmarshal(data, dst) != nil {
		return "字段类型不匹配"
	}
	return ""
}
