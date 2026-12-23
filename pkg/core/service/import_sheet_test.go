package service

import (
	"reflect"
	"strings"
	"testing"

	"github.com/davycun/eta/pkg/core/entity"
	"github.com/stretchr/testify/require"
)

func TestImportHeader(t *testing.T) {
	type record struct {
		entity.BaseEntity
		Name    string `json:"name" binding:"required"`
		Value   int    `json:"value"`
		Display string `json:"display" gorm:"-:all"`
	}
	typ := reflect.TypeOf(record{})
	for _, header := range []string{"name,name", "name,", "name,id", "name,creator_id", "name,display", "value", "other,name"} {
		t.Run(header, func(t *testing.T) {
			sheet := importSheet{columns: strings.Split(header, ",")}
			require.Error(t, sheet.checkHeader(typ))
		})
	}
	sheet := importSheet{columns: []string{"value", "name"}}
	require.NoError(t, sheet.checkHeader(typ))
	var rows []record
	require.Empty(t, sheet.bind([]string{"0", "001"}, &rows))
	require.Equal(t, "001", rows[0].Name)
	_, err := readImportSheet(strings.NewReader("invalid"), typ)
	require.Error(t, err)
}
