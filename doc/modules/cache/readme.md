# 缓存管理

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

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

## 源码入口

[cache/dto.go](../../../pkg/module/cache/dto.go) · [cache/controller.go](../../../pkg/module/cache/controller.go) · [common/cache](../../../pkg/common/cache)
