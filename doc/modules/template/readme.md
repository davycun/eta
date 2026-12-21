# Template · 从模板到动态 API

[建表示例](examples.md) · [实体](entity.md) · [数据操作](dynamic-api.md) · [Skill](../../../skills/eta-template/SKILL.md)

先核实 APP 和模板管理权限。查询已有模板，匹配业务字段和约束后优先复用。没有合适的表再创建。用返回结果和重新查询核实 code、状态、字段名与类型。将 APP、业务用途、模板 ID、实际 code 和字段约束写入项目自己的登记文件，不包含凭据。

模板定义通过 /template 管理，记录通过 /data/{code} 操作。删除或修改模板可能影响已有数据，业务记录编辑页面只操作动态数据接口。
