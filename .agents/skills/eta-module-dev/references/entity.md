# 定义实体和注册信息

- 普通持久化实体嵌入 [entity.BaseEntity](../../../../pkg/core/entity/entity.go)，复用 ID、审计字段等公共能力。关联实体参考现有 BaseEdgeEntity。
- 使用 [表名常量](../../../../pkg/eta/constants/tablename.go) 和项目的 TableName 映射，避免硬编码 schema。
- 在 [实体注册处](../../../../pkg/eta/datin/entity_config.go) 配置 `iface.EntityConfig`（定义见 `pkg/core/iface/config.go`）。
- 核对 Namespace、Name、EntityType、Located、Migrate、Order 和 BaseUrl。
- 仅内部使用的实体按需设置 DisableApi。迁移与接口发布分别决定。
- 区分本地库与 APP 库。使用请求或任务对应的数据库和 APP 上下文，禁止跨 APP 复用未隔离的数据或缓存。

普通实体可对照 [dict](../../../../pkg/module/dict) 和 [EntityConfig 定义](../../../../pkg/core/iface/config.go)。默认 Located 为 APP 库。LocatedAll 会影响通用写入的目标库，使用前明确是否需要同时写平台和 APP。避免跨 APP 复用未隔离的数据或缓存。

核对 JSON 标签、GORM 列、绑定规则和真实序列化结果。检查 id、updated_at、审计字段等系统字段的写入边界。新增或修改表结构时按[迁移清单](migration.md)验证。
