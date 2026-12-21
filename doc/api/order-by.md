# 稳定排序

[接口首页](readme.md) · [分页](pagination.md)

order_by 是有顺序的对象数组。column 为实体字段，asc 为布尔值，显式传 true 升序、false 降序。以下先按修改时间倒序，同一时间按主键升序。

```json
{"order_by":[{"column":"updated_at","asc":false},{"column":"id","asc":true}]}
```

按数据库实际列类型排序。分组查询使用分组列或已验证的统计结果列。未指定排序不能依赖返回顺序。
