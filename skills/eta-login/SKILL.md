---
name: eta-login
description: 在前端项目中实现账号登录、会话续期、退出与当前身份。用于对接 Eta 后端的 /oauth2/login、/oauth2/login_by_code、/oauth2/token_renewal。
---

# 登录与会话

把登录结果接入已有会话状态，核对过期单位和原始请求头。退出时清空用户和应用相关缓存。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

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
