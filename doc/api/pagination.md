# 分页

[接口首页](readme.md) · [排序](order-by.md)

page_num 从 1 开始，默认 1。page_size 默认 10。默认参数读取将小于 1 的值回退到默认值。offset 为 (page_num - 1) × page_size。要显示总页数请设置 auto_count 为 true。只需数量用 [count](count.md)。

```json
{"page_num":2,"page_size":20,"auto_count":true,"order_by":[{"column":"id","asc":true}]}
```

第二页跳过前 20 行。筛选条件变化后重置页码。并发新增会改变分页边界。load_all 或树形查询可能取消普通分页，避免对大表发起无界请求。
