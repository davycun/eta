// Package customsql 提供 APP 内的只读 SQL 查询及版本管理。
package customsql

import (
	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/dorm"
	"github.com/davycun/eta/pkg/core/entity"
	"github.com/davycun/eta/pkg/eta/constants"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type Definition struct {
	SQL      string   `json:"sql"`
	Required []string `json:"required,omitempty"`
	Columns  []string `json:"columns,omitempty"`
	TTL      int      `json:"cache_ttl"`
}

// Query 保存可编辑的草稿，Version 指向当前已发布的快照。
type Query struct {
	entity.BaseEntity
	App     string     `json:"-" gorm:"column:app;not null;<-:create"`
	Code    string     `json:"code" gorm:"not null;<-:create"`
	Name    string     `json:"name" gorm:"not null"`
	Parent  string     `json:"parent" gorm:"not null;index"`
	Draft   Definition `json:"-" gorm:"serializer:json;not null"`
	Version int        `json:"version" gorm:"not null;default:0"`
}

// Version 使用独立 ID。QueryID 与 Version 共同定位历史内容。
type Version struct {
	entity.BaseEntity
	App      string     `json:"-" gorm:"not null"`
	QueryID  string     `json:"query_id" gorm:"not null"`
	Version  int        `json:"version" gorm:"not null"`
	Snapshot Definition `json:"definition" gorm:"serializer:json;not null"`
	Note     string     `json:"note" gorm:"not null"`
	Source   int        `json:"source" gorm:"not null;default:0"`
}

type Folder struct {
	entity.BaseEntity
	App    string `json:"-" gorm:"not null;<-:create"`
	Name   string `json:"name" gorm:"not null"`
	Parent string `json:"parent" gorm:"not null;index"`
}

// ExecutionLog 仅持久化执行元数据，不保存 SQL、参数或结果行。
type ExecutionLog struct {
	entity.BaseEntity
	App     string `json:"-" gorm:"not null;index"`
	Action  string `json:"action" gorm:"not null"`
	QueryID string `json:"query_id" gorm:"index"`
	Code    string `json:"code"`
	Version int    `json:"version"`
	Millis  int64  `json:"ms"`
	Rows    int    `json:"rows"`
	Hit     bool   `json:"hit"`
	Status  string `json:"status" gorm:"not null"`
}

func (Query) TableName(n schema.Namer) string {
	if n == nil {
		return constants.TableSQLQuery
	}
	return n.TableName(constants.TableSQLQuery)
}
func (Version) TableName(n schema.Namer) string {
	if n == nil {
		return constants.TableSQLVersion
	}
	return n.TableName(constants.TableSQLVersion)
}
func (Folder) TableName(n schema.Namer) string {
	if n == nil {
		return constants.TableSQLFolder
	}
	return n.TableName(constants.TableSQLFolder)
}
func (ExecutionLog) TableName(n schema.Namer) string {
	if n == nil {
		return constants.TableSQLLog
	}
	return n.TableName(constants.TableSQLLog)
}
func (Query) AfterMigrator(db *gorm.DB, _ *ctx.Context) error {
	return dorm.CreateUniqueIndex(db, constants.TableSQLQuery, "app", "code")
}
func (Version) AfterMigrator(db *gorm.DB, _ *ctx.Context) error {
	return dorm.CreateUniqueIndex(db, constants.TableSQLVersion, "query_id", "version")
}
