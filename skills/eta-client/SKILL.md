---
name: eta-client
description: 在前端项目中实现接入 Eta HTTP 客户端、请求拦截器和响应解包。用于对接 Eta 后端。
---

# Eta HTTP 客户端

先确认项目是否已有解包逻辑。给普通 JSON、空 result、401、非 JSON 错误分别写测试，避免二次读取 result。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

## 前后端分离与静态部署

当项目要求静态前端时，浏览器直接调用 Eta 或经过 Nginx 同域代理。建表脚本属于开发工具，不需要在部署环境引入 Node 服务。若项目没有已有的配置约定，在入口和登录页先加载同目录的 `./config.js`，读取 `window.APP_CONFIG`（新项目按业务命名）。缺少配置时 baseurl 默认 location.origin，basepath 默认 /。API 前缀独立于页面挂载路径，静态资源和登录跳转使用相对路径。测试根路径、任意子路径、代理前缀和会话失效。

公开示例只提交 config.example.js 和脱敏模型。忽略部署配置、.env*、.eta/ 和本地日志。浏览器和静态资源不能包含开发凭据。首次访问需要用户本人登录。所有数据访问权限由 Eta 服务端执行。

## 确认服务可用

```js
const response = await fetch("/health?middleware=database,redis")
const health = await response.json()
if (!response.ok || !health.database?.health || !health.redis?.health) {
  throw new Error("请检查数据库和 Redis 连接")
}
```

该示例假定同源部署。只请求 GET /health 时检查 HTTP 服务，携带 middleware 才检查指定依赖。

## 统一调用函数

```js
const config = window.APP_CONFIG ?? {}
const origin = config.baseurl?.trim() || location.origin
const prefix = (config.basepath?.trim() || "/").replace(/^\/+|\/+$/g, "")
const baseURL = new URL(origin).origin + (prefix ? "/" + prefix : "")
let authorization = ""
let appId = "" // 需要指定应用时填写

async function api(path, body, method = "POST") {
  const headers = { Accept: "application/json" }
  if (authorization) headers.Authorization = authorization
  if (appId) headers["X-App-Id"] = appId
  const options = { method, headers }
  if (method !== "GET" && method !== "HEAD") {
    headers["Content-Type"] = "application/json"
    options.body = JSON.stringify(body ?? {})
  }
  const response = await fetch(baseURL + path, options)
  const payload = await response.json().catch(() => null)
  if (!response.ok || payload?.success !== true) {
    const error = new Error(payload?.message || "接口未返回预期的 JSON 响应")
    error.status = response.status
    error.code = payload?.code
    throw error
  }
  return payload.result
}
```

这里的 api 已经解开一层响应。后文提到原始响应的 result.data，对应代码中的 `(await api(...)).data`。没有业务返回值时 result 可以省略。

## 跑通登录和第一次查询

```js
async function start(username, password) {
  const session = await api("/oauth2/login", {
    username, password, ...(appId ? { app_id: appId } : {})
  })
  authorization = session.authorization
  const user = await api("/user/current")
  const page = await api("/dict/query", {
    columns: ["id", "name", "category"],
    filters: [{ column: "category", operator: "=", value: "证件类型" }],
    page_num: 1, page_size: 10, auto_count: true
  })
  return { user: user.data, options: page.data ?? [], total: page.total ?? 0 }
}
```

有权访问默认字典且初始化数据完整时，选项中应看到“居民身份证”等条目。可先单独执行用户查询，确认登录与业务接口的问题分别出现在哪一步。

## 如何读取响应

典型的查询响应（节选）如下。ID 使用字符串，避免长整数在 JavaScript 中丢失精度。

```json
{
  "success": true,
  "code": "200",
  "message": "ok",
  "result": {
    "page_num": 1,
    "page_size": 10,
    "data": [{"id": "409618008877570500", "name": "居民身份证"}]
  }
}
```

| 接口 | api 返回值 | 页面处理 |
| --- | --- | --- |
| 登录 | authorization、expires_in、data | 保存本次会话，按秒理解有效期 |
| 列表 | data、total、page_num、page_size | 使用 data 渲染；要求总数时传 auto_count |
| 写入 | 可能包含 rows_affected、data | 依据业务结果刷新列表，零值可能省略 |
| 组合事务 | items | 逐项读取 command、entity_code、result |
| 文件预签名 | 数组 | 逐项读取 pre_signed_url |
| 健康检查、文件流、厂商透传 | 不适用 | 使用 fetch 直接处理原始响应 |

## 联调排查

| 表现 | 先检查 |
| --- | --- |
| 请求根本没有到服务 | 开发代理、baseURL、浏览器跨域提示 |
| 401 | 会话是否过期，Authorization 是否原样传入 |
| 登录成功但看不到数据 | 应用成员关系、当前部门、数据权限、查询条件 |
| 404 | HTTP 方法、前缀、实体的路由配置、可选模块是否注册 |
| 参数绑定失败 | 字段拼写、ID 类型、data 数组与对象、extra 层级。服务启动时开启了未知 JSON 字段检查 |
| 请求超时 | 先确认写入结果，再决定是否重试。不要自动重复创建记录 |
