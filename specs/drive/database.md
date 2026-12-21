# Drive 数据库设计

[模块入口](readme.md) · [需求总览](../readme.md) · [任务清单](tasks.md)

| 实体 | 建议表名 | 业务字段 | 用途 |
| --- | --- | --- | --- |
| 逻辑文件与目录 | `t_drive` | `parent_id`、`name`、`type`、`file_id`、`inherit_auth` | 通过父目录 ID 组织层级。文件通过 `file_id` 关联物理文件，目录的 `file_id` 为空。 |

## 字段与约束

字段对应 [Drive 实体](../../pkg/module/drive/entity.go)。实际列类型遵循 Eta 的数据库适配规则。各实体均使用当前 APP 的 schema。

| 表 | 字段 | Go 类型建议 | 数据库类型建议 | 约束 |
| --- | --- | --- | --- | --- |
| t_drive | parent_id | string | 与主键一致 | 根目录的 parent_id 为空字符串，其他节点指向本 APP 目录，禁止成环 |
| t_drive | name | string | varchar | 必填，显示名与存储路径独立 |
| t_drive | type | int | integer | 必填，区分文件和目录，目录为 1，文件为 2 |
| t_drive | upload_task_id | *string | 与任务主键一致 | 分片完成时写入，唯一索引，其他记录为 NULL。仅服务端使用，任务过期后保留 |
| t_drive | file_id | *string | 与主键一致 | 文件必填，目录为空，仅服务端设置 |
| t_drive | inherit_auth | *bool | boolean | 非空，默认 true，须区分未传与显式 false |

- 已为 `t_drive.parent_id` 和 `t_drive.file_id` 分别建索引，支持目录查询与引用检查。授权复用[现有关系表](permissions.md#授权关系)。

同一父目录下文件和目录共用名称空间，`(parent_id, name)` 建唯一索引。新建、重命名或移动遇到冲突时，从 2 开始寻找可用编号。文件保留最后一个扩展名，例如 `合同 (2).pdf`。目录和没有扩展名的文件在全名后追加编号。

### 根目录

[根目录实现](../../pkg/module/drive/root.go)沿用现有唯一索引。个人根目录的内部名称为 `@home/<当前用户 ID>`，普通名称禁止使用斜杠。团队根目录使用普通名称。个人根目录对外显示“我的文件”，共享视图按显示名搜索。根目录均由服务端创建，通用更新不能移动或重命名根目录。

首次访问时，同一事务创建个人根目录和本人 Admin 授权。并发创建遇到唯一键冲突时读取已有目录。已有目录再次访问时不会自动恢复已撤销的授权。

## Eta 开发规范

- 所有 Go 实体均嵌入 [`entity.BaseEntity`](../../pkg/core/entity/entity.go)，复用 `id`、`created_at`、`updated_at`、`creator_id` 等公共字段。实体定义和表名映射参考[字典实体](../../pkg/module/dict/entity.go)。
- 各实体分别通过 [`iface.EntityConfig`](../../pkg/eta/datin/entity_config.go) 注册，配置实体类型、迁移选项和接口发布范围。对外发布的实体通过 `ControllerConfig.BaseUrl` 指定路由前缀。
- `drive.Drive` 注册的 BaseUrl 为 `/drive`。`file_id` 引用当前 APP 的 [t_file.id](../file/database.md)，由服务端验证上传结果或复制权限后设置。依赖 Drive 的业务附件保存 `drive_id`，直接依赖 File 的业务附件保存 `file_id`。示例见[关联关系](../file/database.md)。两者均不保存临时 URL。
