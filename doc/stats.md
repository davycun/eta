# 统计、分组与窗口查询

[文档首页](readme.md) · [前端接入](client.md) · [通用接口](api.md)

## 工作原理

统计与普通查询共用检索流程，先应用业务和权限条件，再按方法生成统计 SQL。以下示例使用字典数据，不依赖自定义模板。

## 只看数量

`POST /dict/count`

读取 result.total。用于角标时可以省掉查询明细的开销，返回零条时用 total ?? 0。

```js
await api("/dict/count", {
  "filters": [
    {
      "column": "namespace",
      "operator": "=",
      "value": "eta"
    }
  ]
})
```

## 分类统计并筛选分组

`POST /dict/aggregate`

filters 在分组前筛记录，having 在分组后筛统计结果。图表按 category 取标签，item_count 取数值。关系库常用 count、max、min、avg。

```js
await api("/dict/aggregate", {
  "group_columns": [
    "category"
  ],
  "aggregate_columns": [
    {
      "column": "id",
      "agg_func": "count",
      "alias": "item_count"
    }
  ],
  "having": [
    {
      "column": "id",
      "agg_func": "count",
      "operator": ">",
      "value": 1
    }
  ]
})
```

## 明细附带分类总量

`POST /dict/partition`

面向支持窗口函数的数据库。分区查询保留每条明细，并为同一分类附上相同的 category_total。若某分类有 3 条记录，分组返回 1 组，窗口结果则保留 3 行。

```js
await api("/dict/partition", {
  "columns": [
    "id",
    "category",
    "name"
  ],
  "partition_columns": [
    {
      "columns": [
        "category"
      ],
      "agg_column": "id",
      "agg_func": "count",
      "alias": "category_total"
    }
  ]
})
```

## 联调要点

统计结果以当前用户可见范围为准。使用 distinct 与 order_by 时注意排序左侧字段需要与去重字段对应。不同数据库方言和 ES 的能力有差异，先在目标环境验证。

## 源码入口

[service/service_stats.go](../pkg/core/service/service_stats.go) · [dto/aggregate.go](../pkg/core/dto/aggregate.go) · [dorm/agg.go](../pkg/common/dorm/agg.go) · [dorm/partition.go](../pkg/common/dorm/partition.go) · [filter/having.go](../pkg/common/dorm/filter/having.go)
