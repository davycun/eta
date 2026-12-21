# 变更订阅与推送记录

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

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

先确认该实体已启用对应的推送处理。订阅入口以当前实体注册表中的 /subscriber 为准。浏览器内的实时通知另见[WebSocket](../ws/readme.md)。

## 源码入口

[subscribe/entity.go](../../../pkg/module/subscribe/entity.go) · [subscribe/entity_publish.go](../../../pkg/module/subscribe/entity_publish.go) · [plugin/plugin_push](../../../pkg/eta/plugin/plugin_push)
