//go:build !cgo

package customsql

// 未编译 PostgreSQL 解析器时不发布 SQL 路由。
func InitModule() {}
