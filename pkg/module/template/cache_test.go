package template

import (
	"testing"

	"github.com/davycun/eta/pkg/core/entity"
	"github.com/stretchr/testify/require"
)

func TestResolveTemplate(t *testing.T) {
	all := map[string]Template{
		"1": {Code: "device", Status: Ready},
		"2": {Code: "d_device", Status: Ready},
		"3": {Code: "_device", Status: Ready},
		"4": {Code: "custom", Status: Ready, Table: entity.Table{TableName: "inventory"}},
		"5": {Code: "d_custom", Status: "disable"},
		"6": {Code: "another", Status: Ready, Table: entity.Table{TableName: "d_custom"}},
	}
	for key, want := range map[string]string{
		"device": "device", "d_device": "d_device", "d_d_device": "d_device",
		"_device": "_device", "d__device": "_device", "inventory": "custom", "custom": "custom",
	} {
		t.Run(key, func(t *testing.T) {
			row, err := resolveTemplate(all, key)
			require.NoError(t, err)
			require.Equal(t, want, row.Code)
		})
	}
	for _, key := range []string{"evice", "ddevice", "d_d_d_device", "Device", "_", "d_"} {
		_, err := resolveTemplate(all, key)
		require.ErrorContains(t, err, "not found")
	}
	_, err := resolveTemplate(all, "d_custom")
	require.ErrorContains(t, err, "not ready")
	delete(all, "5")
	model, err := resolveTemplate(all, "d_custom")
	require.NoError(t, err)
	require.Equal(t, "another", model.Code)
	delete(all, "6")
	_, err = resolveTemplate(all, "d_custom")
	require.ErrorContains(t, err, "not found")
	all["7"] = Template{Code: "other", Status: Ready, Table: entity.Table{TableName: "inventory"}}
	_, err = resolveTemplate(all, "inventory")
	require.ErrorContains(t, err, "ambiguous")
}
