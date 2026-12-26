# 模板定义字段

[模块首页](readme.md) · [模板实体](../../../pkg/module/template/entity.go) · [BaseEntity](../../api/base-entity.md)

| 字段 | JSON 类型 | 约束与用途 |
| --- | --- | --- |
| namespace | string | 业务命名空间，按项目提供 |
| code | string | 模板唯一编码，建表后回查，按精确值过滤，禁止根据标题猜测 |
| title | string | 展示名称，建议新增时提供 |
| alias | string | 可选别名 |
| type | string | private 为默认值。public 仅开放直接新增业务记录 |
| status | string | 新增必填，ready 或 disable，使用前检查状态 |
| table | object | 新增必填，包含 fields 数组及表配置。结构变更需评估已有数据 |

字段定义使用实际注册类型，每项提供 name、title、type 和 comment。完整 JSON 见[建表示例](examples.md)。结构和状态仅在管理流程修改，不能将 table 直接当业务记录提交。

## 字段类型

按 [ctype 注册表](../../../pkg/common/dorm/ctype/ctype.go) 选择。实际绑定和返回格式取决于服务端字段实现，先在目标 APP 用真实值验证往返。不要直接填写数据库类型名 varchar 或 jsonb。

| 注册名 | 用途和注意事项 |
| --- | --- |
| string、text | 普通文本、长文本。巡检结果存字典编码 |
| bool、integer、bigint、numeric | 布尔、整数和数值。注意显式 false、0 及 JavaScript 精度 |
| time、timestamp、timestamp_tz | 时间字段，核实格式和时区 |
| json、array_int、array_string | 结构化值、整数数组和字符串数组 |
| file、geometry | 文件字段和空间字段，需单独确认数据格式、存储和数据库支持 |

id 是内部注册类型。公共字段由框架提供，不重复声明。关联其他业务对象时可用 string 保存其字符串 ID，关联校验和级联行为由业务服务负责。file 类型本身不会上传附件或授予访问权。

## 唯一约束

要防止重复提交同一次巡检，可另加一个稳定的巡检单号 inspection_no。以下片段合并进 table，并保留原来的 fields。先声明对应列并清理重复数据。仅以设备名唯一会阻止同一设备的下一次巡检。

```json
{"indexes":[{"class":"UNIQUE","fields":["inspection_no"]}]}
```

[TableIndex 与 TableField](../../../pkg/core/entity/table.go) 支持组合索引，列顺序有意义。建议部署方将高级属性配置限制在可信管理人员范围内。table.history、field_updater 和 ra_db_fields 会影响触发器。签名与加密设置涉及敏感材料，不得复制到前端定义或 AI 登记文件。参见[定义字段](api.md#定义字段)及[迁移流程](development.md#变更已有表)。
