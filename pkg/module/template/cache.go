package template

import (
	"fmt"

	"github.com/davycun/eta/pkg/common/errs"
	"github.com/davycun/eta/pkg/core/loader"
	"github.com/davycun/eta/pkg/eta/constants"
	"gorm.io/gorm"
)

var (
	allData = loader.NewCacheLoader[Template, Template](constants.TableTemplate, constants.CacheAllDataTemplate).AddExtraKeyName("code")
)

func SetCacheHasAll(db *gorm.DB, b bool) {
	allData.SetHasAll(db, b)
}

func DelCache(db *gorm.DB, dataList ...Template) {
	for _, v := range dataList {
		if v.ID == "" {
			continue
		}
		allData.Delete(db, v.ID)
	}
}

// LoadByCode resolves an exact code before considering a physical table name.
// A disabled code still owns its name and must never route to another table.
func LoadByCode(db *gorm.DB, code string) (Template, error) {

	if db == nil {
		return Template{}, nil
	}

	all, err := allData.LoadAll(db)
	if err != nil {
		return Template{}, err
	}
	return resolveTemplate(all, code)
}

func resolveTemplate(all map[string]Template, key string) (Template, error) {
	var byTable Template
	matches := 0
	for _, model := range all {
		if model.Code == key {
			return requireReady(model)
		}
		if model.GetTableName() == key {
			byTable = model
			matches++
		}
	}
	switch matches {
	case 0:
		return Template{}, errs.NewClientError(fmt.Sprintf("template[%s] not found", key))
	case 1:
		return requireReady(byTable)
	default:
		return Template{}, errs.NewClientError(fmt.Sprintf("ambiguous template table[%s]", key))
	}
}

func requireReady(model Template) (Template, error) {
	if model.Status != Ready {
		return Template{}, errs.NewClientError(fmt.Sprintf("the template[%s] is not ready", model.Code))
	}
	return model, nil
}
