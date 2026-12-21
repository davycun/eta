package file

import (
	"errors"
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/eta/constants"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// UploadRecord belongs to the uploader, even when File belongs to the first
// writer of the same content. It is independent of expiring multipart tasks.
type UploadRecord struct {
	entity.BaseEntity
	BusinessBound bool   `json:"-" gorm:"not null;default:false;<-:create"`
	FileID        string `json:"file_id" gorm:"column:file_id;not null;<-:create"`
	Name          string `json:"name" gorm:"not null;<-:create"`
}

func (UploadRecord) TableName(n schema.Namer) string {
	if n == nil {
		return constants.TableFileUploadRecord
	}
	return n.TableName(constants.TableFileUploadRecord)
}

func (UploadRecord) AfterMigrator(db *gorm.DB, _ *ctx.Context) error {
	return dorm.CreateIndex(db, constants.TableFileUploadRecord, "creator_id", "file_id")
}

func recordUpload(tx *gorm.DB, c *ctx.Context, id, name string, bind Binding) error {
	if bind != nil {
		if err := bind(tx, id); err != nil {
			return err
		}
	}
	r := UploadRecord{BusinessBound: bind != nil, FileID: id, Name: name}
	return dorm.WithContext(tx, c).Create(&r).Error
}

var ErrUploadPermission = errors.New("file: no upload permission")

func uploadedIDs(db *gorm.DB, c *ctx.Context) *gorm.DB {
	return db.Model(&UploadRecord{}).Where("creator_id = ? AND business_bound = ?", c.GetContextUserId(), false).Select("file_id")
}

// CheckUploadPermission checks every newly bound ID against this APP and user.
// Existing business attachments are read under the business module's own rules.
func CheckUploadPermission(c *ctx.Context, fileIDs []string) error {
	if _, err := config(c); err != nil {
		return err
	}
	unique := make(map[string]struct{}, len(fileIDs))
	for _, id := range fileIDs {
		if strings.TrimSpace(id) == "" {
			return ErrUploadPermission
		}
		unique[id] = struct{}{}
	}
	if len(unique) == 0 {
		return nil
	}
	ids := make([]string, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	db := c.GetAppGorm().WithContext(requestContext(c))
	var count int64
	if err := db.Model(&File{}).Where("id IN ? AND id IN (?)", ids, uploadedIDs(db, c)).Count(&count).Error; err != nil {
		return err
	}
	if count != int64(len(ids)) {
		return ErrUploadPermission
	}
	return nil
}
