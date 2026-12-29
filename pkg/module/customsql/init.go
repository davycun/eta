package customsql

import (
	"os"

	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/module/setting"
)

// InitModule 在 Eta 创建实体路由后注册专用操作。原始 SQL 与参数不写入通用操作日志。
func InitModule() {
	setting.AddDefaultIgnoreLogUri("POST@^/sql/.*")
	setting.AddDefaultIgnoreLoadTableUri("POST@^/sql/.*")
	b := &server{cache: map[[32]byte]entry{}, jobs: map[string]*job{}}
	if os.Getenv("ETA_SQL_COMPILE_CACHE") != "0" {
		b.plans = &planCache{}
	}
	group := global.GetGin().Group("/sql")
	group.POST("/query", b.handle("query"))
	group.POST("/tables", b.handle("tables"))
	group.POST("/execute", b.handle("execute"))
	group.POST("/save", b.handle("save"))
	group.POST("/delete", b.handle("delete"))
	group.POST("/list", b.handle("list"))
	group.POST("/detail", b.handle("detail"))
	group.POST("/history", b.handle("history"))
	group.POST("/publish", b.handle("publish"))
	group.POST("/rollback", b.handle("rollback"))
	group.POST("/debug", b.handle("debug"))
	group.POST("/folder", b.handle("folder"))
	group.POST("/remove_folder", b.handle("remove_folder"))
	group.POST("/logs", b.handle("logs"))
	group.POST("/export", b.handle("export"))
	group.POST("/progress", b.handle("progress"))
	group.POST("/download", b.handle("download"))
}
