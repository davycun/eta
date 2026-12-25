package service

import (
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/dorm/filter"
	"github.com/davycun/eta/pkg/core/dto"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/module/dict"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestExportParallelMerge(t *testing.T) {
	dir := t.TempDir()
	started, release := make(chan struct{}), make(chan struct{})
	rows := func(page, size int) ([][]string, error) {
		var data [][]string
		for i := (page - 1) * size; i < min(page*size, 2300); i++ {
			id := strconv.Itoa(i)
			data = append(data, []string{id, fmt.Sprintf("%019d", i), "=1+1", "", id})
		}
		return data, nil
	}
	b := exportBatch{2300, 1000, 2, 1 << 20, func(page, size int) ([][]string, error) {
		switch page {
		case 1:
			close(started)
			select {
			case <-release:
			case <-time.After(10 * time.Second):
				return nil, errExport
			}
		case 2:
			select {
			case <-started:
			case <-time.After(10 * time.Second):
				return nil, errExport
			}
		}
		return rows(page, size)
	}}
	var counts []int
	digest, err := b.run(dir, func(n int) error {
		if len(counts) == 0 {
			close(release)
		}
		counts = append(counts, n)
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, []int{1000, 2000, 2300}, counts)
	b.fetch = rows
	again, err := b.run("", nil)
	require.NoError(t, err)
	require.Equal(t, digest, again)
	require.NoError(t, mergeBooks(dir, []ExportColumn{{Name: "编号"}, {Name: "内容"}, {Name: "空"}, {Name: "序号"}}, 2300, 1000))
	f, err := excelize.OpenFile(filepath.Join(dir, "result.xlsx"))
	require.NoError(t, err)
	defer f.Close()
	data, err := f.GetRows("Sheet1")
	require.NoError(t, err)
	require.Len(t, data, 2301)
	require.Equal(t, []string{"编号", "内容", "空", "序号"}, data[0])
	for i, row := range data[1:] {
		require.Equal(t, []string{fmt.Sprintf("%019d", i), "=1+1", "", strconv.Itoa(i)}, row)
	}
	formula, err := f.GetCellFormula("Sheet1", "B2")
	require.NoError(t, err)
	require.Empty(t, formula)
}

func TestExportFailures(t *testing.T) {
	b := exportBatch{2, 1, 2, 1 << 20, nil}
	for _, kind := range []string{"error", "panic", "short", "duplicate", "progress", "size"} {
		t.Run(kind, func(t *testing.T) {
			batch := b
			if kind == "size" {
				batch.maxBytes = 1
			}
			batch.fetch = func(page, size int) ([][]string, error) {
				if page == 2 {
					switch kind {
					case "error":
						return nil, errors.New("failed")
					case "panic":
						panic("failed")
					case "short":
						return nil, nil
					case "duplicate":
						page = 1
					}
				}
				return [][]string{{strconv.Itoa(page), "ok"}}, nil
			}
			dir := t.TempDir()
			_, err := batch.run(dir, func(n int) error {
				if kind == "progress" {
					return errExport
				}
				return nil
			})
			require.Error(t, err)
			require.NoFileExists(t, filepath.Join(dir, "result.xlsx"))
		})
	}
	require.Error(t, mergeBooks(t.TempDir(), []ExportColumn{{Name: "x"}}, 1, 1))
	require.Error(t, ConfigureExport(ExportLimits{}))
}

func TestExportValidation(t *testing.T) {
	ec := &iface.EntityConfig{Table: entity.Table{EntityType: reflect.TypeOf(dict.Dictionary{})}}
	for _, q := range []ExportInput{
		{Name: "../a"}, {Fields: []ExportColumn{{Field: "name"}, {Field: "name"}}}, {Fields: []ExportColumn{{Field: "missing"}}},
		{Filters: []filter.Filter{{Column: "id", Operator: "bad"}}}, {Filters: []filter.Filter{{Column: "id", Operator: "in", Value: []any{}}}},
	} {
		require.Error(t, q.prepare(ec, 10))
	}
	var q ExportInput
	require.NoError(t, q.prepare(ec, 10))
	require.Equal(t, "id", q.Order[0].Column)
	require.Error(t, q.prepare(ec, 1))
	ec.DisableMethod = []iface.Method{iface.MethodQuery}
	require.Error(t, q.prepare(ec, 10))
}

type exportCustom struct{ iface.Service }

func (exportCustom) Query(p *dto.Param, r *dto.Result) error {
	if p.Filters[0].Value != "input" {
		return errExport
	}
	p.Filters[0].Value = "changed by hook"
	if p.OnlyCount {
		r.Total = 1
		return nil
	}
	r.Data = []map[string]any{{"id": "123", "name": "masked", "value": strings.Repeat("0", 3)}}
	return nil
}
func TestExportCustomQuery(t *testing.T) {
	q := ExportRequest{NewQuery: func() iface.Service { return exportCustom{} }}
	q.Filters = []filter.Filter{{Column: "name", Operator: "=", Value: "input"}}
	q.Fields = []ExportColumn{{Field: "name"}, {Field: "value"}}
	count, err := q.query(0, 10)
	require.NoError(t, err)
	require.EqualValues(t, 1, count.Total)
	rows, err := q.rows(1, 10)
	require.NoError(t, err)
	require.Equal(t, [][]string{{"123", "masked", "000"}}, rows)
	require.Equal(t, "input", q.Filters[0].Value)
}
