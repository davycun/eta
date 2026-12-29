# Go 项目接入

Eta 在 pkg/module/init.go 的 InitModules 中调用 customsql.InitModule。查询只支持 PostgreSQL。

## 构建与升级

在宿主项目主包目录执行 `CGO_ENABLED=1 go build .` 使用原生解析器，需要 C 编译器。执行 `CGO_ENABLED=0 go build .` 使用内嵌的 go-pgquery 和 wazero，无需外部解析服务。两种模式均注册全部 17 个操作。首次解析会初始化 WASM 实例，需预留启动时间和内存。为控制内存，WASM 解析器一次运行一个调用，执行和等待合计上限 8，满载时返回 429。缓存命中时无需等待解析器，数据库执行仍可并发。直接查询密集或冷启动敏感时优先使用原生构建。初始化异常返回通用错误，检查服务端日志，禁止绕过校验直接执行 SQL。

原来关闭 CGO 的应用升级前，请排查宿主自定义的同名路由和网关转发，确认 APP 迁移与菜单授权。关闭 CGO 已不能停用接口。分发时保留 pg_query_go/v6 及底层组件声明。WASM 构建还需随附 go-pgquery 的 LICENSE、NOTICE.txt 和相关运行时许可。

## 编译缓存

默认开启。启动前设置 `ETA_SQL_COMPILE_CACHE=0` 可单独关闭，重启后生效。每个模块实例最多保留 128 项，每项最多 512 个词法单元、32 个物理表，键与编译文本等字符串合计上限 32 KiB。超限正常执行但不写入缓存。每个已发布版本只保留最近一种展开形态。高频切换分支或数组长度可能重新编译。

执行已发布查询及按 ID 或 code 导出可复用编译结果。每次仍绑定新值、核对 APP 和来源版本并检查权限。直接查询、直接导出、调试和保存校验不复用。结果缓存独立由 `cache_ttl` 控制，执行日志中的命中字段仅表示结果缓存。排查数据新鲜度时先检查发布版本和结果缓存设置。

## 迁移与权限

1. 在 pkg/eta/datin/entity_config.go 核对四个 APP 实体。新 APP 走统一迁移。已有 APP 由管理员 POST /app/migrate，明确指定 app_ids 和 dbs，例如 `{"app_ids":["520000000000000001"],"dbs":["db"]}`。不要省略应用范围。
2. 核对 t_sql_folder、t_sql_query、t_sql_version、t_sql_log 及查询编码和历史版本唯一索引。四个实体均禁用通用 CRUD，通过 [专用操作](api.md) 维护，宿主无需再次注册。
3. 使用独立 APP schema 和受限数据库角色。当前 template.HasTablePermission 仍为联调占位，SQL 侧额外检查模板就绪、物理表名唯一、本人创建或获授 Read。正式函数接入并验证撤权前请勿向生产用户开放菜单。

按 POST 操作配置菜单。未命中菜单的普通用户无法调用。t_sql_query 为资源表，角色授权使用现有 Auth2Role 的 from_table 和 auth_table 指向该表，from_id 指向查询 ID。创建者可管理本人查询。另有 t_sql_folder、t_sql_version、t_sql_log。执行日志按 APP 清理 30 天以前的记录。

单次只读事务 30 秒，进程内并发上限 8，分页响应数据最多 8 MiB。异步导出以单个结果流写入 XLSX，最多 100000 行、64 MiB 行 JSON，超限失败。进程内最多保留 32 个导出任务，文件完成后保留一小时。任务不跨实例共享，进程重启后不可恢复。需要同实例路由和临时目录清理。发布前验证真实授权、日志脱敏和下游接入。

## Go 服务调用已发布报表

下游经 HTTP 复用登录者的菜单、资源和表授权。以下函数适用于标准 JSON 部署，传入可信 API 根地址、原始 Authorization 和有超时的上下文。生产使用 HTTPS。使用 code 调用可避免在部署间硬编码定义 ID。

```go
package reports

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "strings"

    "github.com/davycun/eta/pkg/module/customsql"
)

func Sales(ctx context.Context, base, authorization string) (customsql.Result, error) {
    var out struct {
        Success bool `json:"success"`
        Result customsql.Result `json:"result"`
    }
    req, err := http.NewRequestWithContext(ctx, "POST", strings.TrimRight(base, "/")+"/sql/execute",
        bytes.NewBufferString(`{"code":"sales_by_region","page_size":20}`))
    if err != nil { return out.Result, err }
    req.Header.Set("Authorization", authorization)
    req.Header.Set("Content-Type", "application/json")
    client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
    res, err := client.Do(req)
    if err != nil { return out.Result, err }
    defer res.Body.Close()
    if res.StatusCode != 200 { return out.Result, fmt.Errorf("report HTTP %d", res.StatusCode) }
    dec := json.NewDecoder(res.Body)
    dec.UseNumber()
    if err := dec.Decode(&out); err != nil { return customsql.Result{}, err }
    if !out.Success { return customsql.Result{}, fmt.Errorf("report failed") }
    return out.Result, nil
}
```

检查返回 Columns 和 Rows，再根据 Number 和 Size 请求后续页。业务扩展优先使用模板字段和已发布定义。当前没有公开的编译器插件、直接执行服务或缓存替换接口。
