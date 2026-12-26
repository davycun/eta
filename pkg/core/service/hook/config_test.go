package hook_test

import (
	"reflect"
	"testing"

	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/service/hook"
	"github.com/stretchr/testify/require"
)

func TestType(t *testing.T) {
	et := reflect.TypeOf(hook.SrvConfig{})
	ptr := reflect.New(et).Interface()
	list := reflect.New(reflect.SliceOf(et)).Interface()
	require.IsType(t, &[]hook.SrvConfig{}, list)
	require.Empty(t, *list.(*[]hook.SrvConfig))
	require.IsType(t, &hook.SrvConfig{}, ptr)
	cfg := ptr.(*hook.SrvConfig)
	cfg.EC = &iface.EntityConfig{}
	cfg.EC.TableName = "d_survey"
	require.Equal(t, "d_survey", cfg.GetTableName())
}
