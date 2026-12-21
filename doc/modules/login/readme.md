# 登录与会话

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

账号登录在本地库查找有效账号，校验密码，再根据应用及用户关系生成登录结果。登录返回的 result 本身包含 authorization、expires_in（秒）和 data。新建会话时 data 包含 user 和 app。复用已有会话的路径可能只返回令牌和剩余时间，页面可通过 /user/current 获取资料。后续请求将 authorization 原样放入 Authorization 请求头。

## 账号登录

`POST /oauth2/login`

username、password 来自登录表单，appId 来自当前应用配置。未指定应用时可省略 app_id。这里直接发送表单字段，外层不包 data 或 args。

```js
const session = await api("/oauth2/login", { username, password, app_id: appId })
authorization = session.authorization
const profile = await api("/user/current")
```

## 使用已配置的授权码渠道

`POST /oauth2/login_by_code`

provider 必须是后端已注册的渠道，code 由对应渠道提供。phone 遵循手机号校验规则。先和部署方确认渠道配置。

```js
const session = await api("/oauth2/login_by_code", {
  login_type: provider, code, app_id: appId, phone
})
authorization = session.authorization
```

## 续期与退出

`GET /oauth2/token_renewal`

续期延长当前会话，响应没有新令牌。退出用 POST /oauth2/logout，退出后同时清空用户信息及菜单。

```js
await api("/oauth2/token_renewal", undefined, "GET")
// 用户点击退出时
try { await api("/oauth2/logout") } finally { authorization = "" }
```

## 联调要点

业务接口返回 401 时提示重新登录，避免自动重复提交写请求。GET /oauth2/access_token 面向服务间调用，浏览器应用使用上述用户登录流程。

## 源码入口

[oauth2/controller.go](../../../pkg/module/user/login/oauth2/controller.go) · [oauth2/dto.go](../../../pkg/module/user/login/oauth2/dto.go) · [oauth2/login_result.go](../../../pkg/module/user/login/oauth2/login_result.go) · [middleware/auth.go](../../../pkg/eta/middleware/auth.go)
