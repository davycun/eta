# 通用 API 参考

[认证](authentication.md) · [请求](request.md) · [响应](response.md) · [错误处理](error.md) · [公共实体](base-entity.md)

从模块取得前缀、开放方法和字段约束，再选操作。所有默认路由使用 POST。静态示例前缀 /dict，动态前缀 /data/{code}，code 必须从当前 APP 的模板元数据取得。模板管理使用 /template。操作说明中的字典示例不可直接套用到字段不同的表。

| 功能 | 相对路径 | 业务权限 |
| --- | --- | --- |
| [新增记录](create.md) | `/create` | 创建 |
| [按版本更新](update.md) | `/update` | 编辑 |
| [按条件更新](update-by-filters.md) | `/update_by_filters` | 编辑 |
| [按版本删除](delete.md) | `/delete` | 删除 |
| [按条件删除](delete-by-filters.md) | `/delete_by_filters` | 删除 |
| [分页查询](query.md) | `/query` | 读取 |
| [按 ID 查看详情](detail.md) | `/detail/{id}` | 读取 |
| [统计记录数](count.md) | `/count` | 读取 |
| [分组聚合](aggregate.md) | `/aggregate` | 读取 |
| [窗口统计](partition.md) | `/partition` | 读取 |
| [导入](import.md) | /import | 预留 |
| [导出](export.md) | /export | 预留 |

默认注册要求 DisableApi 为 false。EnableMethod、DisableMethod 非空时需核实版本和处理器，当前筛选分支把所有方法映射到了 Create，不能据此推断可用性。模块专用路由独立定义，尤其不要把本契约套到 Drive。

[过滤条件](filters/readme.md) · [字段](columns.md) · [分页](pagination.md) · [排序](order-by.md) · [递归](recursive.md) · [树](tree.md) · [场景示例](examples.md)

示例基于默认关系库实现，实际返回字段可因实体、权限和回调变化。字典十项操作已用 PostgreSQL 测试，动态表须在目标 APP 验证。
