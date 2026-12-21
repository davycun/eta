# 递归选择

[接口首页](readme.md) · [树形展示](tree.md)

在具有父子关系的实体上，recursive_filters 指定遍历起点。is_up 默认 false，向下查后代，true 向上查祖先。tree_depth 控制遍历深度，边界语义依实现核对。filters 是结果约束，默认查询构造器对普通条件、递归候选和权限范围取交集。

```json
{"recursive_filters":[{"column":"id","operator":"=","value":"1001"}],"is_up":false,"tree_depth":3,"columns":["id","parent_id","name"]}
```

先在小树验证起点、叶节点和不可见中间节点，再调整深度。动态表仅有 parent_id 字段不保证支持所有树形回调。
