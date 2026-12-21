# AND 与 OR

[Filters](readme.md)

logical_operator 放在被连接的后一项。首项无需设置。filters 子数组生成括号。避免在同一节点同时放 column 和子组，因为构造器会分别追加两者。

```json
{"filters":[
  {"filters":[{"column":"status","operator":"=","value":1},{"logical_operator":"or","column":"status","operator":"=","value":2}]},
  {"column":"amount","operator":">","value":10000},
  {"filters":[{"column":"department_id","operator":"=","value":"1001"},{"logical_operator":"or","column":"creator_id","operator":"=","value":"1002"}]}
]}
```

以上为假设已有相应业务字段的合同表。等价条件为 (status = 1 OR status = 2) AND amount > 10000 AND (department_id = '1001' OR creator_id = '1002')。权限范围仍由服务端计算。把最后一个 OR 移到外层会改变范围。
