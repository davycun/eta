# 外部接口转发

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

转发器按路径中的 vendor 查找服务端配置，再向目标服务转发方法、查询参数和请求体。可按方法、路径及响应状态配置缓存。成功时透传上游响应，不能预设 Eta 的 result 格式。

## 读取外部目录

`GET /forward/catalog/items`

示例假定已配置 catalog 厂商且其 /items 返回 JSON。路径和响应字段由接入方约定。

```js
const response = await fetch(baseURL + "/forward/catalog/items?page=1", {
  headers: { Authorization: authorization }
})
if (!response.ok) throw new Error("目录读取失败")
const catalog = await response.json()
```

## 提交条件

`POST /forward/catalog/search`

search 和 keyword 是示例上游约定。转发器会按服务端规则处理请求头，前端根据上游 Content-Type 解析。

```js
const response = await fetch(baseURL + "/forward/catalog/search", {
  method: "POST",
  headers: { Authorization: authorization, "Content-Type": "application/json" },
  body: JSON.stringify({ keyword: "水泵" })
})
const body = await response.text()
```

## 联调要点

出现旧数据时先检查厂商的 cache_uri 和过期配置。浏览器使用预配置的厂商名称，目标地址由后台维护。

## 源码入口

[forward/config.go](../../../pkg/module/forward/config.go) · [forward_srv/controller.go](../../../pkg/module/forward/forward_srv/controller.go) · [forward/cache.go](../../../pkg/module/forward/cache.go)
