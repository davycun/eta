# 第三方登录

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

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

## 源码入口

[oauth2/registry.go](../../../pkg/module/user/login/oauth2/registry.go) · [oauth2/login_code.go](../../../pkg/module/user/login/oauth2/login_code.go) · [constants/login.go](../../../pkg/eta/constants/login.go) · [module/third](../../../pkg/module/third)
