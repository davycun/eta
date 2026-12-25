package entity

import (
	"github.com/davycun/eta/pkg/eta/constants"
	"gorm.io/gorm/schema"
)

const DataTaskMerging = "合并中"

// ExportArtifact is private. The public task row is never a storage capability.
type ExportArtifact struct {
	BaseEntity
	Owner       string
	App         string
	Target      string
	Route       string
	Code        string
	RequestJSON string `gorm:"type:text" json:"-"`
	StorageCode string
	ObjectKey   string `json:"-"`
	Digest      string
	Size        int64
	ExpiresAt   int64 `gorm:"index"`
}

func (ExportArtifact) TableName(n schema.Namer) string {
	if n == nil {
		return constants.TableExportArtifact
	}
	return n.TableName(constants.TableExportArtifact)
}
