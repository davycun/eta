package service

import (
	"errors"
	"reflect"
	"testing"

	"github.com/davycun/eta/pkg/core/entity"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestImportBatchSize(t *testing.T) {
	typ := reflect.TypeOf(entity.BaseEntity{})
	size, err := importBatchSize(nil, 0, typ)
	require.NoError(t, err)
	require.Equal(t, 1000, size)
	size, err = importBatchSize(nil, 200, typ)
	require.NoError(t, err)
	require.Equal(t, 200, size)
	requested := 11
	size, err = importBatchSize(&requested, 200, typ)
	require.NoError(t, err)
	require.Equal(t, 11, size)
	requested = 10000
	size, err = importBatchSize(&requested, 0, typ)
	require.NoError(t, err)
	require.LessOrEqual(t, size*len(reflect.VisibleFields(typ)), 60000)
}

func TestImportSplit(t *testing.T) {
	rows := make([]importRow, 1000)
	for i := range rows {
		rows[i].number = i + 2
	}
	for _, tc := range []struct {
		name    string
		err     error
		retry   bool
		success bool
	}{
		{"clean", nil, true, true},
		{"duplicate", &importDataError{gorm.ErrDuplicatedKey}, true, true},
		{"disabled", &importDataError{gorm.ErrDuplicatedKey}, false, false},
		{"hook", gorm.ErrDuplicatedKey, true, false},
		{"connection", errors.New("connection failed"), true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := importProgress{task: &entity.DataTask{}}
			calls := 0
			var inserted []int
			err := writeImportRows(rows, &p, tc.retry, func(batch []importRow) ([]importRow, error) {
				calls++
				if tc.err != nil && batch[0].number <= 323 && batch[len(batch)-1].number >= 323 {
					return batch, tc.err
				}
				for _, row := range batch {
					inserted = append(inserted, row.number)
				}
				return batch, nil
			})
			if !tc.success {
				require.Error(t, err)
				require.Equal(t, 1, calls)
				require.Zero(t, p.task.ProcessedCount)
				return
			}
			require.NoError(t, err)
			require.EqualValues(t, 1000, p.task.ProcessedCount)
			if tc.err == nil {
				require.Equal(t, 1, calls)
				require.Len(t, inserted, 1000)
			} else {
				require.LessOrEqual(t, calls, 21)
				require.Len(t, inserted, 999)
				require.Equal(t, 323, p.failures[0].Row)
				require.EqualValues(t, 1, p.task.FailCount)
				require.NotContains(t, inserted, 323)
			}
			for i := 1; i < len(inserted); i++ {
				require.Greater(t, inserted[i], inserted[i-1])
			}
		})
	}
}
