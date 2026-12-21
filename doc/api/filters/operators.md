# 操作符

[Filters](readme.md) · [组合](logical.md)

默认关系库 Filter 声明以下 11 个操作符。使用小写和单个空格。表中示例值使用 JSON，SQL 仅表示语义。不同驱动、ES 和专用端点需单独验证。

| operator | 适用类型 | value 示例 | 语义与边界 |
| --- | --- | --- | --- |
| = | 标量 | "active" | 等于，不能用来匹配 NULL |
| != | 标量 | "closed" | 不等于，不包含 NULL |
| > | 数值、时间 | 100 | 不含下界 |
| >= | 数值、时间 | 100 | 含下界 |
| < | 数值、时间 | 200 | 不含上界 |
| <= | 数值、时间 | 200 | 含上界 |
| in | 标量列 | ["1001","1002"] | 值属于集合，数组非空且类型一致 |
| not in | 标量列 | [1,2] | 集合中不要带 null，另行处理空列 |
| like | 文本 | "%合同%" | % 匹配任意长度，_ 匹配单字符。大小写依数据库 |
| is | 可空列 | null | IS NULL |
| is not | 可空列 | null | IS NOT NULL |

```json
{"filters":[{"column":"id","operator":"in","value":["1001","1002"]},{"column":"remark","operator":"is not","value":null}]}
```

时间值按实体要求使用毫秒整数或时间字符串。字符串形式的 null 在当前解释器中也可能被当作 SQL NULL。不要推断支持 between、contains、ilike 或正则操作符。
