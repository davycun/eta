---
name: eta-ws
description: 在前端项目中实现Eta WebSocket 实时消息与订阅。用于对接 Eta 后端的 /ws/push。
---

# WebSocket 消息（可选）

先确认服务已启用模块和握手认证。组件卸载关闭连接，重连时重新加载业务状态，未开启时保留查询路径。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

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
