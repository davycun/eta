# Drive 数据库设计

[模块入口](readme.md) · [需求总览](../readme.md) · [任务清单](tasks.md)

| 实体 | 建议表名 | 业务字段 | 用途 |
| --- | --- | --- | --- |
| 逻辑文件与目录 | `t_drive` | `parent_id`、`name`、`type`、`file_id`、`inherit_auth` | 通过父目录 ID 组织层级。文件通过 `file_id` 关联物理文件，目录的 `file_id` 为空。 |

## 字段与约束

以下类型为迁移设计草案。实际列类型遵循 Eta 的数据库适配规则。各实体均使用当前 APP 的 schema。

| 表 | 字段 | Go 类型建议 | 数据库类型建议 | 约束 |
| --- | --- | --- | --- | --- |
| t_drive | parent_id | string | 与主键一致 | 目录模式下根目录无父节点，其他节点指向本 APP 目录，禁止成环 |
| t_drive | name | string | varchar | 必填，显示名与存储路径独立 |
| t_drive | type | int | integer | 必填，区分文件和目录，枚举值待定 |
| t_drive | file_id | *string | 与主键一致 | 文件必填，目录为空，仅服务端设置 |
| t_drive | inherit_auth | *bool | boolean | 非空，默认 true，须区分未传与显式 false |

- 建议为 `t_drive.parent_id` 和 `t_drive.file_id` 分别建索引，支持目录查询与引用检查。授权复用[现有关系表](permissions.md#授权关系)。

## Eta 开发规范

- 所有 Go 实体均嵌入 [`entity.BaseEntity`](../../pkg/core/entity/entity.go)，复用 `id`、`created_at`、`updated_at`、`creator_id` 等公共字段。实体定义和表名映射参考[字典实体](../../pkg/module/dict/entity.go)。
- 各实体分别通过 [`iface.EntityConfig`](../../pkg/eta/datin/entity_config.go) 注册，配置实体类型、迁移选项和接口发布范围。对外发布的实体通过 `ControllerConfig.BaseUrl` 指定路由前缀。
- `drive.Drive` 的 BaseUrl 为 `/drive`。`file_id` 引用当前 APP 的 [t_file.id](../file/database.md)，由服务端验证上传结果或复制权限后设置。其他业务独立引用 File。
