# 在 Go 项目中使用动态表

[指南](readme.md) · [HTTP 契约](api.md) · [巡检示例](examples.md) · [集成测试](../../../pkg/module/template/data/documented_test.go)

## 注册和请求链路

1. 沿用 Eta 启动流程，加载[实体配置](../../../pkg/eta/datin/entity_config.go)、[模板回调](../../../pkg/module/template/template_srv/init.go)、认证和表解析中间件。使用默认模块集合时不要重复调用 InitModule。精简集成需保留 APP 数据库、配置、缓存和对应表的迁移。
2. eta_template 使用 template.Template 和 t_template，迁移回调为 code 建唯一索引。eta_data 注册 /data/:code，Migrate 为 false。动态表在创建定义时生成，无需为每个 code 新增 Go Controller。
3. POST /template/create 经默认控制器、Service 和[修改回调](../../../pkg/module/template/template_srv/service_callback.go)处理。写入前检查列名，缺省时生成 code 和表名，并验证配置的签名、加密和 RA 字段。写入后用 cfg.TxDB [建表、建索引和触发器](../../../pkg/module/template/template_srv/service_callbacks_create.go)，包括公共字段。创建后标记需重新加载模板缓存，更新和删除使旧缓存失效。
4. /data/inspection 请求由 [LoadTable](../../../pkg/eta/middleware/template.go) 在当前 APP 通过 LoadByCode 找到 ready 模板，按物理表名合并 Setting 覆盖项，构造本次请求的 EntityConfig。Table 通过字段定义生成运行时结构，通用操作按该表名和权限范围执行。条件更新也应使用解析后的表名，匿名 Go 结构无法可靠提供表名。

## 编码与表名

LoadByCode 对 code 精确匹配优先，缺失时才比较 GetTableName()。见[同名场景](api.md#编码解析规则)。组合事务和通用实体工厂先找已注册的实体，再对动态模板执行这一规则。调用方如果必须锁定某份定义，应校验返回的 Code 和模板 ID。不要手工删除前缀，也不要将自定义表名当作新的业务编码。

权限配置的 tb_name 建议使用真实物理表名。权限过滤比较表名时只去掉一次完整的 d_ 前缀，d_device 与 d_d_device 保持不同。按表名和去掉一层前缀的键注册的 Hook 可能共享名称。自定义回调处理前应检查 cfg.GetTableName() 和 APP，避免相邻模板执行相同业务逻辑。

## 权限与数据归属

[服务授权](../../../pkg/eta/plugin/plugin_auth/template.go)在加载旧记录之前执行。APP 管理员和创建者可操作全部记录。其他成员先检查定义 Read，再按物理表名和本次操作匹配数据权限。多个普通过滤规则取交集，递归规则仅支持读取。没有该操作的规则时允许全部，有规则但未命中时返回 403。仅配置 Read 仍允许修改和删除，需分别限制 Edit、Delete。历史读取沿用原定义范围。指定 ID 混入无权目标时整批拒绝，条件写入只影响交集。

注册通用插件并保留请求的模板上下文。这里使用 APP 数据库查询权限，受控读取走数据库。自定义服务直接执行 SQL 时须自行实现等效校验。模板管理不受默认菜单忽略列表或 disable_perm_filter 放宽。按 [数据库说明](database.md) 迁移后再切换业务流量。

公开填写默认每次一条，同一 APP、模板和直连 IP 每自然分钟 60 次。启动前可设置 plugin_auth.PublicSubmissionLimits 的 Rows 和 PerMinute。计数依赖 Redis，反向代理后的多个用户可能共用同一个直连 IP。

## Go 示例

以下函数供已经完成业务授权的服务检查巡检模型。调用时传入当前请求的 APP 数据库，不能用平台库代替。LoadByCode 只负责加载定义和检查状态，本函数不代替数据权限判断，也没有执行 HTTP 中间件的 Setting 合并。

```go
package inspection

import (
    "errors"

    "github.com/davycun/eta/pkg/module/template"
    "gorm.io/gorm"
)

func CheckInspection(db *gorm.DB) error {
    if db == nil {
        return errors.New("missing APP database")
    }
    model, err := template.LoadByCode(db, "inspection")
    if err != nil {
        return err
    }
    if model.Code != "inspection" || model.Namespace != "demo" {
        return errors.New("unexpected inspection template")
    }
    required := map[string]bool{"device_name": true, "outcome": true}
    for _, f := range model.Table.Fields {
        if f.Type == "string" {
            delete(required, f.Name)
        }
    }
    if len(required) != 0 {
        return errors.New("inspection fields missing or incompatible")
    }
    return nil
}
```

要限制 outcome 只能取 ok、issue，可在启动时用 [hook.AddModifyCallback](../../../pkg/core/service/hook/hook.go) 按实际表名 d_inspection 注册校验，检查当前 APP 和写入方法。新增、局部更新和条件更新分别处理。局部更新要区分未传值与显式清空。应用若有多表原子性要求，设计独立业务服务和数据库约束。多次 HTTP 写入间没有共享事务。

## 变更已有表

1. 在当前 APP 精确查询，并读取完整定义、id 和 updated_at。对照真实数据库列、索引及已有数据。默认建表使用 CREATE TABLE IF NOT EXISTS，已有物理表不代表结构一致。
2. [更新回调](../../../pkg/module/template/template_srv/service_callbacks_update.go)禁止修改已有 code 和物理表名。比较完整 fields、indexes、历史开关及其他配置，评估删列、类型转换、索引重建和触发器变化。先备份并在副本验证迁移及恢复，避免将只读投影直接回传。
3. 经确认后对单个模板按版本提交完整定义，检查成功项和失败项。不同数据库的 DDL 事务能力有差异。超时或异常时同时检查元数据、物理结构和旧数据，避免盲目重放。
4. 重新读取定义，用已有记录和新记录分别验证查询、编辑与统计。同步前端模型和环境登记。禁用模板会使动态读取失败，恢复状态前核实变更原因。
5. [删除回调](../../../pkg/module/template/template_srv/service_callbacks_delete.go)会重命名业务表，并按配置处理历史表及触发器。不能将删除模板作为清空测试行或普通撤销操作。

## 本地验收

使用本地专用 PostgreSQL 与 Redis，按项目测试配置初始化 http_tes。在仓库根目录执行以下命令。用例生成随机 inspection_ 编码，测试结束后只清理本次测试定义及其物理表，不应指向生产环境。

```sh
go test ./pkg/module/template/data -run '^TestDocumentedTemplate$' -count=1
```
