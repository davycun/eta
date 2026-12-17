---
name: eta-cache
description: 在前端项目中实现Eta 缓存管理页面、Redis 键分页和过期时间。用于对接 Eta 后端的 /cache/scan、/cache/detail/:key、/cache/set。
---

# 缓存管理

仅面向管理端。扫描按 cursor 继续，空页不代表结束。写入删除须明确范围，不用通配符清理联调数据。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

管理端通过游标分批浏览 Redis 键。scan 直接返回 result.keys、result.cursor，detail 返回 value 与按秒表示的 ttl。示例仅针对独立测试环境的 demo 命名空间。

## 扫描一页

`POST /cache/scan`

下一次请求使用返回游标，游标为 0 或被省略时结束。count 是扫描提示，单页为空仍需检查游标。

```js
await api("/cache/scan", {
  "cursor": 0,
  "match": "demo:inspection:*",
  "count": 20
})
```

## 读取测试值

`GET /cache/detail/:key`

value 的显示方式取决于实际类型。键可能在两次请求之间自然过期。

```js
const key = "demo:inspection:summary"
const detail = await api("/cache/detail/" + encodeURIComponent(key), undefined, "GET")
```

## 写入短期测试值

`POST /cache/set`

expiration 单位为秒。写入后用上一节读取，在过期后再次验证。

```js
await api("/cache/set", {
  "key": "demo:inspection:summary",
  "value": "ready",
  "expiration": 60
})
```

## 联调要点

POST /cache/del 接收 keys 数组并支持模式匹配。管理页面执行删除前应列出将要操作的键并让操作者确认。
