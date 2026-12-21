# 树形返回

[接口首页](readme.md) · [递归选择](recursive.md)

with_tree 负责结果组织，recursive_filters 决定遍历范围。只有实现相应树形能力的实体才能依赖嵌套 children。with_parent 用于请求父节点信息，仍需模块支持。默认均为 false。

```json
{"filters":[{"column":"namespace","operator":"=","value":"doc_demo"}],"with_tree":true,"columns":["id","parent_id","name"]}
```

用于小型字典树。大目录宜按 parent_id 逐层加载。不能把不可见父节点当作可自由查询的记录。
