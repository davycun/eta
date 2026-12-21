# 数据库到 Elasticsearch 的同步

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

db2es 解析实体配置、选择数据库，按 eid 排序，通过数据库加载器和 ES 写入器同步。服务会检查索引并执行前后回调。需要实际接入 ES 且目标表有对应配置。

## 检查依赖

`GET /health`

检查 HTTP 状态及 database.health、es.health。健康检查使用顶层字段。

```js
const response = await fetch(baseURL + "/health?middleware=database,es")
const health = await response.json()
```

## 同步指定实体

`POST /reload/db2es`

仅在已为 inspection 模板启用 ES 的测试应用执行。table_name 可用模板编码或实体注册名，param 必须提供。空查询条件可能覆盖整张表的读取范围。

```js
await api("/reload/db2es", {
  "concurrent": false,
  "items": [
    {
      "table_name": "inspection",
      "param": {}
    }
  ]
})
```

## 联调要点

多项默认顺序执行。优先在小规模测试库核对结果与服务日志。/app/migrate 负责结构迁移，数据重载应单独安排。

## 源码入口

[reload/dto.go](../../../pkg/module/reload/dto.go) · [reload/service.go](../../../pkg/module/reload/service.go) · [reload/service_db2es.go](../../../pkg/module/reload/service_db2es.go) · [reload/check.go](../../../pkg/module/reload/check.go)
