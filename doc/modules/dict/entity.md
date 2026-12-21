# 字典字段

[接口](readme.md) · [公共字段](../../api/base-entity.md) · [实体源码](../../../pkg/module/dict/entity.go)

| JSON 字段 | 类型 | 新增与修改 | 查询和过滤 |
| --- | --- | --- | --- |
| namespace | string | 新增必填，修改命名空间前检查引用 | 通常以 = 限定业务 |
| category | string | 可选，可空包装 | 分类过滤或分组 |
| name | string | 可选，可空包装 | 显示名，可做 like 查询 |
| alias | string | 可选，可空包装 | 别名 |
| code | string | 可选，可空包装，修改前核实业务引用 | 精确过滤，显式请求该列 |
| parent_id | string | 可选，根节点通常为空串 | 直属父节点 ID |
| order | integer | 可选，Go 零值 0，写零时显式选列 | 数值排序 |
| children | Dictionary[] | 只读关联 | 按树形能力返回，不作为过滤列 |
| parent | Dictionary | 只读关联 | 按模块填充，不作为过滤列 |

可空包装表示 Go 可表达缺失值，不承诺所有写入场景都能通过 null 清空。未返回字段不代表数据库值为空。
