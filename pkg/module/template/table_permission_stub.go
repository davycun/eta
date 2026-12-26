package template

import (
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/module/authorize/auth"
)

// HasTablePermission 是自定义 SQL 联调占位函数，始终返回 true，不能用于实际鉴权。
// TODO: 接入 Template 正式实现，按当前 APP 和用户批量校验所有物理表。
func HasTablePermission(ct *ctx.Context, tableNames []string, authType auth.Type) (bool, error) {
	return true, nil
}
