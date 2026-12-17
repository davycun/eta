---
name: eta-subscribe
description: 在前端项目中实现业务变更订阅、Webhook 和投递记录。用于对接 Eta 后端的 /subscriber/create、/subscriber/query、/publish/query。
---

# 变更订阅与推送记录

使用服务端可访问的接收地址与真实物理表名。浏览器只管理配置和记录，验证回调到达与失败响应。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

订阅配置将物理表与接收服务关联，写入回调负责触发推送。创建和更新推送新值，删除推送旧值。服务异步发送，接收端应返回 HTTP 200，业务保存成功并不代表回调已完成。接收方是可被服务端访问的 HTTP 服务，前端负责管理订阅与查看推送记录。

## 登记接收端

`POST /subscriber/create`

将示例地址替换为自己的测试接收服务。url 与 target 组合唯一。接收方按 application/json 处理 data 数组。

```js
await api("/subscriber/create", {
  "data": [
    {
      "method": "POST",
      "target": "t_dictionary",
      "url": "https://example.invalid/events/dictionary"
    }
  ]
})
```

## 查找已有订阅

`POST /subscriber/query`

使用返回的订阅 id 查询投递记录。这里的 t_dictionary 是字典实体的表名，注册名是 eta_dict。

```js
await api("/subscriber/query", {
  "filters": [
    {
      "column": "target",
      "operator": "=",
      "value": "t_dictionary"
    }
  ],
  "columns": [
    "id",
    "url",
    "target",
    "method"
  ]
})
```

## 核对投递结果

`POST /publish/query`

在测试应用变更一条字典记录后，查看对端状态、响应和推送次数。接收方应能处理重复通知。

```js
await api("/publish/query", {
  "filters": [
    {
      "column": "sub_id",
      "operator": "=",
      "value": "SUB_ID"
    }
  ],
  "columns": [
    "sub_id",
    "status",
    "method",
    "count",
    "response"
  ]
})
```

## 联调要点

先确认该实体已启用对应的推送处理。订阅入口以当前实体注册表中的 /subscriber 为准。浏览器内的实时通知另见WebSocket。
