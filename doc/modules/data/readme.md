# 动态数据与巡检记录

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

请求路径中的 code 决定表结构。LoadTable 从当前应用加载模板、合并表设置，再把配置放进请求上下文供 Controller 绑定字段。下列示例依赖[巡检模板](../template/examples.md)，outcome 采用[字典](../dict/examples.md)中的业务编码。

## 批量提交巡检结果

`POST /data/inspection/create`

客户端只将模板定义的业务字段和允许的公共字段放入 data。保存后重查，获取记录 id。

```js
await api("/data/inspection/create", {
  "data": [
    {
      "device_name": "一号泵",
      "outcome": "ok"
    },
    {
      "device_name": "二号泵",
      "outcome": "issue"
    }
  ]
})
```

## 筛选异常设备

`POST /data/inspection/query`

结果列表来自 result.data。若只有上一步的两条数据且均可见，本次查询应显示二号泵。

```js
await api("/data/inspection/query", {
  "columns": [
    "id",
    "device_name",
    "outcome",
    "updated_at"
  ],
  "filters": [
    {
      "column": "outcome",
      "operator": "=",
      "value": "issue"
    }
  ],
  "page_size": 20,
  "page_num": 1,
  "auto_count": true
})
```

## 按结果统计

`POST /data/inspection/aggregate`

按 outcome 分组，devices 表示每组记录数。同一台设备巡检多次会计入多条。

```js
await api("/data/inspection/aggregate", {
  "group_columns": [
    "outcome"
  ],
  "aggregate_columns": [
    {
      "column": "id",
      "agg_func": "count",
      "alias": "devices"
    }
  ]
})
```

## 更正记录

`POST /data/inspection/update`

row 来自异常列表。保存后重新加载列表与统计，确认记录已移出异常组。

```js
await api("/data/inspection/update", {
  data: [{ id: row.id, updated_at: row.updated_at, outcome: "ok" }]
})
```

## 联调要点

找不到模板时，依次检查应用、code 和模板定义。路径使用 inspection，物理表名 d_inspection 用于数据库配置，两者不能混用。

## 源码入口

[middleware/template.go](../../../pkg/eta/middleware/template.go) · [template/dynamicstruct.go](../../../pkg/module/template/dynamicstruct.go) · [service/service_retrieve.go](../../../pkg/core/service/service_retrieve.go)
