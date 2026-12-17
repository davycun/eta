---
name: eta-third
description: 在前端项目中实现钉钉、企业微信、微信和浙政钉登录。用于对接 Eta 后端的 /oauth2/login_by_code。
---

# 第三方登录

匹配渠道、扫码或应用内场景与应用配置。授权码由渠道提供，服务端凭据不得进入前端。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

浏览器通过已配置的第三方渠道取得授权码，Eta 按 login_type 分派至渠道实现，换取外部身份并查找已关联的本地用户。平台配置和身份映射需要提前完成。

## 钉钉扫码

`POST /oauth2/login_by_code`

钉钉服务端处理会取用户 UnionId 并匹配本地用户。phone 字段有 mobile 校验，按部署要求传入。

```js
const session = await api("/oauth2/login_by_code", {
  login_type: "eta_ding_qrcode", code: callbackCode, app_id: appId, phone
})
authorization = session.authorization
```

## 企业微信应用内登录

`POST /oauth2/login_by_code`

应用内和扫码的类型要区分。相同接口也支持 eta_wecom_qrcode、eta_wechat_service、eta_wechat_qrcode、eta_zzd_service、eta_zzd_qrcode 和 eta_ding_service。

```js
const session = await api("/oauth2/login_by_code", {
  login_type: "eta_wecom_service", code: providerCode, app_id: appId, phone
})
```

## 联调要点

前端只提交授权结果。出现用户未找到时检查渠道身份绑定和应用成员关系。第三方 SDK 目录中存在的服务不一定有独立 HTTP 路由。
