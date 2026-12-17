---
name: eta-forward
description: 在前端项目中实现通过 Eta 转发外部厂商 API。用于对接 Eta 后端的 /forward/catalog/items、/forward/catalog/search。
---

# 外部接口转发

核对已配置厂商及上游响应格式。专门处理状态码和非 JSON 返回，不走默认 result 解包。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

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
