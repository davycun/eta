package template

import (
	"testing"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/stretchr/testify/require"
)

// 正式权限函数接入时一并替换此占位测试。
func TestHasTablePermissionStub(t *testing.T) {
	for _, tables := range [][]string{nil, {"d_order"}, {"d_order", "d_customer"}} {
		allowed, err := HasTablePermission(&ctx.Context{}, tables, auth.Read)
		require.NoError(t, err)
		require.True(t, allowed)
	}
}
