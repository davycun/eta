package setting

import (
	"fmt"

	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/davycun/eta/pkg/common/logger"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/eta/constants"
	"gorm.io/gorm"
)

type StorageConfig struct {
	storage.Storage
	DefaultCode  string                      `json:"default_code,omitempty"`
	Instances    map[string]storage.Instance `json:"instances,omitempty"`
	PublicFolder string                      `json:"public_folder,omitempty"` // [仅 default app 有效] 公共目录
}

func GetStorageConfig(db *gorm.DB) (StorageConfig, bool) {
	cfg, err := GetConfig[StorageConfig](db, ConfigStorageCategory, ConfigStorageName)
	if err != nil {
		logger.Errorf("load storage config err %s", err)
		return StorageConfig{}, false
	}
	return cfg, true
}

func AddDefaultStorageConfig(cf StorageConfig) {
	defaultSettingMap[ConfigStorageCategory+ConfigStorageName] = Setting{
		Namespace: constants.NamespaceEta,
		Category:  ConfigStorageCategory,
		Name:      ConfigStorageName,
		Content:   ctype.Json{Data: &cf, Valid: true},
	}
}

// ResolveStorage selects the current default for new objects, or the exact
// persisted code for reads and cleanup. No credentials are cached globally.
func (cfg StorageConfig) ResolveStorage(code string) (string, storage.Driver, error) {
	var instance storage.Instance
	if cfg.Instances == nil && cfg.DefaultCode == "" {
		if code != "" && code != "default" {
			return "", nil, fmt.Errorf("%w: unknown storage %q", storage.ErrInvalidConfig, code)
		}
		code = "default"
		var err error
		instance, err = storage.LegacyInstance(cfg.Storage)
		if err != nil {
			return "", nil, err
		}
	} else {
		if code == "" {
			code = cfg.DefaultCode
		}
		var ok bool
		instance, ok = cfg.Instances[code]
		if !ok || code == "" {
			return "", nil, fmt.Errorf("%w: unknown storage %q", storage.ErrInvalidConfig, code)
		}
	}
	driver, err := instance.NewDriver()
	if err != nil {
		return "", nil, fmt.Errorf("storage %q: %w", code, err)
	}
	return code, driver, nil
}
