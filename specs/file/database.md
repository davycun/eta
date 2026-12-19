# File 数据库设计

[模块入口](readme.md) · [需求总览](../readme.md) · [任务清单](tasks.md)

| 实体 | 建议表名 | 业务字段 | 用途 |
| --- | --- | --- | --- |
| 物理文件 | `t_file` | `storage_code`、`storage_path`、`size`、`sha256`、`extension`、`mime_type` | 记录存储实例编码、对象位置、字节数、摘要和文件类型。 |
| 上传任务 | `t_file_upload` | 目标、文件信息、分片计划、进度、到期时间 | 持久化[分片与续传](upload.md)进度。 |

业务记录直接引用 `t_file.id`。物理文件不维护业务目录、显示名称或业务授权关系，不建立 `r_drive2data`。

```mermaid
flowchart LR
    A[t_drive.file_id] --> F[t_file.id]
    B[t_contract.attachment_id] --> F
    C[t_user.avatar_id] --> F
```

## 字段与约束

以下类型为迁移设计草案。实际列类型遵循 Eta 的数据库适配规则。各实体均使用当前 APP 的 schema。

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

## 上传任务

独立建立 `t_file_upload`。下列字段是设计草案。任务 ID 用于恢复进度，不能充当下载或业务关联的文件 ID。

| 数据 | 建议字段 | 约束 |
| --- | --- | --- |
| 身份与目标 | `id`、`creator_id`、业务上下文 | 前两项继承 BaseEntity。具体授权上下文由调用方提供，字段待定 |
| 文件信息 | `name`、`size`、`sha256`、`mime_type` | 恢复时须匹配初始化的文件 |
| 分片计划 | `part_size`、`part_count`、`storage_code` | 固定分片字节数、片数和目标实例 |
| 进度 | `status`、`expires_at`、已确认分片清单 | 支持乱序并发写入、恢复和过期扫描。分片清单持久化方式待定 |
| 提交结果 | `t_file.id` | 用于完成请求重试，避免重复新增 |

建议按状态和过期时间建索引。任务状态只能通过上传流程变更，仅供内部使用。

## Eta 开发规范

- 所有 Go 实体均嵌入 [`entity.BaseEntity`](../../pkg/core/entity/entity.go)，复用 `id`、`created_at`、`updated_at`、`creator_id` 等公共字段。实体定义和表名映射参考[字典实体](../../pkg/module/dict/entity.go)。
- 各实体分别通过 [`iface.EntityConfig`](../../pkg/eta/datin/entity_config.go) 注册，配置实体类型、迁移选项和接口发布范围。对外发布的实体通过 `ControllerConfig.BaseUrl` 指定路由前缀。
- `t_file` 和 `t_file_upload` 参与迁移，配置 `ControllerConfig: iface.ControllerConfig{DisableApi: true}`，通过专用接口提供文件操作。
