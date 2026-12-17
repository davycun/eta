---
name: eta-stats
description: 在前端项目中实现分组统计、聚合、图表与窗口查询。用于对接 Eta 后端的 /dict/count、/dict/aggregate、/dict/partition。
---

# 统计、分组与窗口查询

先确认维度、指标、聚合前后筛选和去重口径。测试空结果与同组多条记录，避免把分区总数再次求和。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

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
