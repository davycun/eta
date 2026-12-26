package menu

import (
	"github.com/davycun/eta/pkg/common/utils"
	"strings"
)

// AllowsSQL 完整匹配 SQL 模块的 POST 操作，避免授权 query 时同时匹配其他路径。
func (a ApiList) AllowsSQL(uri string) bool {
	if !strings.HasPrefix(uri, "/sql/") || strings.Count(uri, "/") != 2 {
		return false
	}
	for _, v := range a {
		method := v.Method
		if method == "" {
			method = "*"
		}
		if utils.IsMatchedUri("POST", uri, method+"@^("+v.Uri+")$") {
			return true
		}
	}
	return false
}
