package menu_srv

import (
	"net/url"
	"slices"
	"strings"
	"unicode"

	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/core/iface"
	"github.com/davycun/eta/pkg/core/service/hook"
	"github.com/davycun/eta/pkg/module/menu"
)

func validateLinks(values []menu.Menu) error {
	for _, m := range values {
		if m.Type == menu.Blank && !validLink(m.Url) {
			return errs.NewClientError("新页签菜单的 url 必须是 HTTP(S) 完整地址或站内相对路径")
		}
	}
	return nil
}

func validLink(raw string) bool {
	// 浏览器会忽略部分空白并将反斜杠视为路径分隔符。
	if raw == "" || strings.TrimSpace(raw) != raw || strings.ContainsRune(raw, '\\') || strings.HasPrefix(raw, "//") || strings.IndexFunc(raw, unicode.IsControl) >= 0 {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	if !u.IsAbs() {
		return u.Host == ""
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

// 普通更新默认逐条提交，在第一条写入前检查所有补丁。条件更新在事务内回读后检查。
func validatePatches(cfg *hook.SrvConfig, old, patches []menu.Menu) error {
	if cfg.Method != iface.MethodUpdate {
		return nil
	}
	byID := make(map[string]menu.Menu, len(old))
	for _, m := range old {
		byID[m.ID] = m
	}
	for _, p := range patches {
		m, ok := byID[p.ID]
		if !ok {
			continue
		}
		if p.Type != "" || slices.Contains(cfg.Param.Columns, "type") {
			m.Type = p.Type
		}
		if p.Url != "" || slices.Contains(cfg.Param.Columns, "url") {
			m.Url = p.Url
		}
		if err := validateLinks([]menu.Menu{m}); err != nil {
			return err
		}
		byID[p.ID] = m
	}
	return nil
}

// 冲突写入可仅覆盖 type 或 url，必须校验数据库内实际生效的组合。
func validateConflict(cfg *hook.SrvConfig, values []menu.Menu) error {
	conflict := cfg.Param.Conflict
	if conflict.DoNothing || len(conflict.DoUpdates) == 0 {
		return nil
	}
	ids := make([]string, 0, len(values))
	for _, m := range values {
		ids = append(ids, m.ID)
	}
	var saved []menu.Menu
	if err := dorm.Table(cfg.TxDB, cfg.GetTableName()).Select("type", "url").Where("id IN ?", ids).Find(&saved).Error; err != nil {
		return err
	}
	return validateLinks(saved)
}
