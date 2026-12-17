---
name: eta-reload
description: 在前端项目中实现数据库到 Elasticsearch 的数据同步。用于对接 Eta 后端的 /health、/reload/db2es。
---

# 数据库到 Elasticsearch 的同步

先核对 ES 与索引配置，明确目标表和影响规模。提供人工触发与状态提示，避免页面自动重试。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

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
