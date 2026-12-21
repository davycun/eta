# WebSocket 消息（可选）

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

当前默认模块入口没有调用 ws_api.InitModule。接入方启用后会运行 Hub、订阅推送消息，并用 GET /ws/push 升级连接。以下示例仅适用于已启用该模块并完成握手认证配置的部署。

## 建立连接

`GET /ws/push`

浏览器原生 WebSocket 不使用 api 封装。先确认服务端支持项目采用的浏览器握手方式。

```js
const url = new URL(baseURL + "/ws/push", location.href)
url.protocol = url.protocol === "https:" ? "wss:" : "ws:"
const socket = new WebSocket(url)
```

## 消费消息

`GET /ws/push`

帧外层为统一响应，消息位于 result。expectedKey 和 refreshView 由业务定义。组件卸载时调用 socket.close()，重新连接后按需重查当前状态。

```js
socket.onmessage = event => {
  const { result: message } = JSON.parse(event.data)
  if (message.message_key === expectedKey) refreshView(message.data)
}
```

## 联调要点

默认部署应使用对应查询接口刷新页面。只有服务端注册路由、消息订阅和客户端事件处理均已完成时才能验证实时更新。

## 源码入口

[module/init.go](../../../pkg/module/init.go) · [ws_api/init.go](../../../pkg/module/ws_api/init.go) · [ws_api/controller.go](../../../pkg/module/ws_api/controller.go) · [ws/sender.go](../../../pkg/core/ws/sender.go)
