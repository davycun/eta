// Package drive manages logical files and folders within a single APP.
package drive

import (
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/eta/constants"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

const (
	Folder = 1
	File   = 2
)

type Drive struct {
	entity.BaseEntity
	UploadTaskID *string `json:"-" gorm:"column:upload_task_id;<-:create"`
	ParentID     string  `json:"parent_id" gorm:"column:parent_id;not null;index"`
	Name         string  `json:"name" gorm:"not null"`
	Type         int     `json:"type" gorm:"not null;<-:create"`
	FileID       *string `json:"file_id,omitempty" gorm:"column:file_id;index;<-:create"`
	InheritAuth  *bool   `json:"inherit_auth" gorm:"not null;default:true"`
}

func (Drive) TableName(n schema.Namer) string {
	if n == nil {
		return constants.TableDrive
	}
	return n.TableName(constants.TableDrive)
}
func (Drive) AfterMigrator(db *gorm.DB, _ *ctx.Context) error {
	if err := dorm.CreateUniqueIndex(db, constants.TableDrive, "parent_id", "name"); err != nil {
		return err
	}
	return dorm.CreateUniqueIndex(db, constants.TableDrive, "upload_task_id")
}
