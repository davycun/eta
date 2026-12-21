# File 数据库设计

[模块入口](readme.md) · [需求总览](../readme.md) · [任务清单](tasks.md)

| 实体 | 建议表名 | 业务字段 | 用途 |
| --- | --- | --- | --- |
| 物理文件 | `t_file` | `storage_code`、`storage_path`、`size`、`sha256`、`extension`、`mime_type` | 记录存储实例编码、对象位置、字节数、摘要和文件类型。 |
| 上传记录 | `t_file_upload_record` | `file_id`、`name`、继承的 `creator_id` 和 `created_at` | 记录每次成功上传，为新增附件关联提供依据。 |
| 上传任务 | `t_file_upload` | 目标、文件信息、分片计划、进度、到期时间 | 持久化[分片与续传](upload.md)进度。 |

业务模块选择一种关联方式。依赖 Drive 时保存 `t_drive.id`，直接接入 File 时保存 `t_file.id`。物理文件不维护业务目录、显示名称或业务授权关系，不建立 `r_drive2data`。

```mermaid
flowchart LR
    A[t_drive.file_id] --> F[t_file.id]
    B[合同附件方案 A · drive_id] --> D[t_drive.id]
    D --> A
    E[合同附件方案 B · file_id] --> F
    C[t_user.avatar_id] --> F
```

## 字段与约束

物理文件已按 [File 实体](../../pkg/module/file/entity.go) 注册并迁移。实际列类型遵循 Eta 的数据库适配规则。各实体均使用当前 APP 的 schema。

| 表 | 字段 | Go 类型建议 | 数据库类型建议 | 约束 |
| --- | --- | --- | --- | --- |
| t_file | storage_code | string | varchar | 必填，引用[稳定实例编码](storage.md#多实例配置) |
| t_file | storage_path | string | varchar | 必填，实例内对象键 |
| t_file | size | int64 | bigint | 非空，字节数不得为负 |
| t_file | sha256 | string | char(64) | 非空，统一十六进制表示 |
| t_file | extension | string | varchar | 可缺省，不用于鉴权和去重 |
| t_file | mime_type | string | varchar | 可缺省，供内容响应使用 |

- `t_file(sha256, size)` 在每个 schema 建联合唯一索引，不包含存储实例编码。多个实例共享同一个 APP 的去重范围。
- `storage_code` 取代早期草案中的 `storage_type`。驱动、Bucket 与密钥由配置解析，文件记录不保存凭据。

## 上传记录

[UploadRecord](../../pkg/module/file/record.go) 按 APP 建表。每次普通上传、已授权秒传或首次成功完成分片都追加一条，保留本次文件名。相同内容可由不同用户以不同文件名上传，`(creator_id, file_id)` 建普通联合索引，允许同一用户多次上传。物理文件的 creator_id 仅代表最初写入者。

business_bound 为非空布尔值，默认 false。通过业务绑定回调写入时为 true，仅 false 的上传记录用于 File 直传秒传和新增绑定校验。

物理文件入库或命中去重时，上传记录写入同一事务。分片完成还在此事务内回填任务结果。重复完成同一任务不会增加记录。任务过期回收保留上传记录。记录用于验证新增绑定资格，不能替代下载权限或业务引用计数。未对迁移前文件自动推断历史上传者。

## 上传任务

独立建立 `t_file_upload`。实现见 [UploadTask](../../pkg/module/file/entity.go)。任务 ID 用于恢复进度，不能充当下载或业务关联的文件 ID。

| 数据 | 字段 | 约束 |
| --- | --- | --- |
| 身份与目标 | `id`、`creator_id`、`target` | 前两项继承 BaseEntity。目标由业务服务端构造，不能直接透传客户端输入 |
| 文件信息 | `name`、`size`、`sha256` | 恢复时须匹配初始化的文件 |
| 分片计划 | `part_size`、`part_count`、`part_concurrency`、`ttl_seconds`、`storage_code` | 固定分片字节数、片数和目标实例 |
| 进度 | `pending`、`parts`、`expires_at` | JSON 分别保存待确认键和已确认分片的对象键、摘要。到期时间为 Unix 毫秒 |
| 提交结果 | `file_id` 引用 `t_file.id` | 用于完成请求重试，避免重复新增 |

按 expires_at 建索引。file_id 非空表示已完成，过期后清除任务。任务状态只能通过上传流程变更，仅供内部使用。

## Eta 开发规范

- 所有 Go 实体均嵌入 [`entity.BaseEntity`](../../pkg/core/entity/entity.go)，复用 `id`、`created_at`、`updated_at`、`creator_id` 等公共字段。实体定义和表名映射参考[字典实体](../../pkg/module/dict/entity.go)。
- 各实体分别通过 [`iface.EntityConfig`](../../pkg/eta/datin/entity_config.go) 注册，配置实体类型、迁移选项和接口发布范围。对外发布的实体通过 `ControllerConfig.BaseUrl` 指定路由前缀。
- `t_file`、`t_file_upload` 和 `t_file_upload_record` 参与迁移，配置 `ControllerConfig: iface.ControllerConfig{DisableApi: true}`，通过专用接口提供文件操作。
