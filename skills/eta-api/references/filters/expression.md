# Expression 与 ExpVar

[Filters](readme.md) · [函数兼容性](functions.md)

expr 对象内的 expr 是表达式模板，vars 为按出现顺序排列的变量数组。每个问号匹配一个变量。type 为 column 时 value 是实体列名，value 时是常量。变量数量不匹配会导致构造失败。外层 operator 和 value 用于比较计算结果。

```json
{"filters":[{"expr":{"expr":"lower(?)","vars":[{"type":"column","value":"name"}]},"operator":"=","value":"memo"}]}
```

含义为 lower(name) = 'memo'。只使用经维护者审核且针对目标数据库验证的固定模板，用户只提供类型明确的值。不要从搜索框、URL 或模型输出直接构造表达式。无 vars 时解释器可能按列名处理。逻辑组合优先使用 filters。
