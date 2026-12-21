# Filters 使用指南

[通用 API](../readme.md) · [操作符](operators.md) · [条件组合](logical.md) · [表达式](expression.md) · [函数](functions.md) · [场景库](examples.md)

filters 是条件数组，供 query、count、aggregate、partition 和条件写入使用。先在模块字段表确认列名、类型和可见范围。专用控制器可能只支持其中一部分。

| 键 | 类型 | 使用方式 |
| --- | --- | --- |
| column | string | 普通条件的实体字段，使用 JSON 对应的数据库列名 |
| operator | string | 比较符，普通条件必须显式填写 |
| value | 任意 JSON 值 | 与列和比较符匹配，集合用数组，空判断用 null |
| logical_operator | string | 与前一项的连接词，默认 and，也可用 or |
| filters | Filter[] | 子条件组，以括号组合 |
| expr | Expression | 经核实的表达式，替代普通列 |

```json
{"filters":[{"column":"category","operator":"=","value":"demo"}]}
```

**条件写入前必须核对范围。** 底层构造器可能跳过无效字段表达式或操作符，剩余条件的范围可能扩大。应用应按字段清单、操作符白名单和值类型校验每个叶子，拒绝空组和空集合。先用 query 展示命中 ID，再用 count 复核，优先对已选记录执行带版本的更新或删除。
