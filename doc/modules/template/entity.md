# 模板定义字段

[模块首页](readme.md) · [模板实体](../../../pkg/module/template/entity.go) · [BaseEntity](../../api/base-entity.md)

| 字段 | JSON 类型 | 约束与用途 |
| --- | --- | --- |
| namespace | string | 业务命名空间，按项目提供 |
| code | string | 模板唯一编码，建表后回查，按精确值过滤，禁止根据标题猜测 |
| title | string | 展示名称，建议新增时提供 |
| alias | string | 可选别名 |
| status | string | 新增必填，ready 或 disable，使用前检查状态 |
| table | object | 新增必填，包含 fields 数组及表配置。结构变更需评估已有数据 |

字段定义使用实际注册类型，每项提供 name、title、type 和 comment。完整 JSON 见[建表示例](examples.md)。结构和状态仅在管理流程修改，不能将 table 直接当业务记录提交。
