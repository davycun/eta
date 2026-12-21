package setting

import (
	"sync"

	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"golang.org/x/exp/maps"
)

var (
	defaultMu         sync.RWMutex
	defaultSettingMap = make(map[string]Setting) //category+name -> Setting
)

// Registry 添加默认的配置，在setting表初次创建的时候会把内容写入数据库
func Registry(settingList ...Setting) {
	defaultMu.Lock()
	defer defaultMu.Unlock()
	for _, v := range settingList {
		defaultSettingMap[v.Category+v.Name] = v
	}
}

// GetDefault
// 可以提供默认值的获取后修改在Registry
func GetDefault[T any](category, name string) T {
	var t T
	defaultMu.RLock()
	s, ok := defaultSettingMap[category+name]
	defaultMu.RUnlock()
	if !ok {
		return t
	}
	if ctype.IsValid(s.Content) {
		switch v := s.Content.Data.(type) {
		case T:
			t = v
		case *T:
			t = *v
		}
	}
	return t
}

func defaultSettings() []Setting {
	defaultMu.RLock()
	defer defaultMu.RUnlock()
	return maps.Values(defaultSettingMap)
}
