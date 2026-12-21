// Package file manages physical objects. Business modules own their access rules.
package file

import (
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/eta/constants"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type File struct {
	entity.BaseEntity
	StorageCode string `json:"-" gorm:"not null;comment:存储实例编码"`
	StoragePath string `json:"-" gorm:"not null;comment:对象键"`
	Size        int64  `json:"size" gorm:"not null;check:size >= 0;comment:字节数"`
	SHA256      string `json:"sha256" gorm:"column:sha256;type:char(64);not null;comment:文件摘要"`
	Extension   string `json:"extension,omitempty"`
	MimeType    string `json:"mime_type,omitempty"`
}

func (File) TableName(n schema.Namer) string {
	if n == nil {
		return constants.TableFile
	}
	return n.TableName(constants.TableFile)
}

func (File) AfterMigrator(db *gorm.DB, _ *ctx.Context) error {
	return dorm.CreateUniqueIndex(db, constants.TableFile, "sha256", "size")
}

// UploadTask is internal. Only UploadPlan is returned to the caller.
type UploadTask struct {
	entity.BaseEntity
	Target          string                   `gorm:"not null"`
	Name            string                   `gorm:"not null"`
	Size            int64                    `gorm:"not null"`
	SHA256          string                   `gorm:"column:sha256;type:char(64);not null"`
	StorageCode     string                   `gorm:"not null"`
	PartSize        int64                    `gorm:"not null"`
	PartCount       int64                    `gorm:"not null"`
	PartConcurrency int                      `gorm:"not null"`
	TTLSeconds      int64                    `gorm:"column:ttl_seconds;not null"`
	ExpiresAt       int64                    `gorm:"not null;comment:过期时间毫秒"`
	Pending         map[string]bool          `gorm:"serializer:json;type:text" json:"-"`
	Parts           map[int64]UploadPartInfo `gorm:"serializer:json;type:text" json:"-"`
	FileID          string                   `gorm:"column:file_id"`
}

type UploadPartInfo struct {
	Key    string `json:"key"`
	Digest string `json:"sha256"`
}

func (UploadTask) TableName(n schema.Namer) string {
	if n == nil {
		return constants.TableFileUpload
	}
	return n.TableName(constants.TableFileUpload)
}
func (UploadTask) AfterMigrator(db *gorm.DB, _ *ctx.Context) error {
	return dorm.CreateIndex(db, constants.TableFileUpload, "expires_at")
}
