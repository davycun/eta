# BaseEntity 公共字段

[接口首页](readme.md) · [选择字段](columns.md)

以 JSON 字段名交互。字段是否实际返回取决于投影、权限、空值和实体回调。

| 名称 | 类型 | 使用规则 |
| --- | --- | --- |
| id | string | 业务主键。通常由服务端生成，保存原始字符串，不经 JavaScript Number |
| eid | integer | 数据库内部编号，不能替代 id |
| created_at | 时间字符串 | 创建时间，服务端维护，解析时保留时区 |
| updated_at | integer | 毫秒版本。按记录修改和删除必传上次获取的值，不能使用本机时间 |
| creator_id / updater_id | string | 创建人与最后修改人，由身份上下文确定 |
| creator_dept_id / updater_dept_id | string | 创建及更新部门，按模块填充 |
| extra | JSON | 实体扩展数据，结构取决于模块。区别于请求顶层控制参数 extra |
| remark | string | 备注，是否允许写入取决于实体 |

按 ID 更新后应采纳新版本或重新查询。业务若使用关联实体，还需查清 from_id、to_id 的方向。动态表先获取字段清单，不假定全部公共字段都可编辑。
