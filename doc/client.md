# 前端接入与错误处理

[文档首页](readme.md) · [登录](modules/login/readme.md) · [通用接口](api.md)

## 第一次接入

1. 按 [README](../readme.md#快速开始) 启动服务。准备测试账号、已迁移的应用和相应权限。
2. 下例使用浏览器原生 Fetch，假定页面与 Eta 同源。分开部署时，将 baseURL 改成前端开发代理前缀或已允许跨域请求的服务地址，不带末尾斜杠。
3. 各章节示例均在异步函数或 ES 模块中执行。先加载下方封装，再按需运行独立代码块。大写 ID 占位符替换为真实字符串，row、file 等由页面提供。
4. 示例适用于普通 JSON 接口。已启用[传输加密](modules/security/readme.md)的部署应复用项目的协议客户端。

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
const baseURL = ""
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

源码见 [统一响应](../pkg/core/controller/process.go)、[响应结构](../pkg/core/dto/param.go)、[配置入口](../cmd/server/config.go)。
