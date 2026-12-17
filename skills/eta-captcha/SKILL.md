---
name: eta-captcha
description: 在前端项目中实现图形验证码、短信验证码和手机号登录。用于对接 Eta 后端的 /captcha/image_code、/captcha/sms_code、/oauth2/login_by_code。
---

# 图形验证码与短信登录

设计获取图片、倒计时、重新获取及提交四个状态。保留验证码前导零，测试时避免发送真实短信。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

图形验证码服务生成图片并将校验信息暂存。发送短信时按配置检查图形码，使用 login_template 发送六位数字，短信校验记录保存 60 秒。需要目标应用已配置短信渠道。

## 获取图片

`POST /captcha/image_code`

data 是编码后的图片字符串，按返回内容判断是否已带 data URI 前缀。点击刷新时重新获取并清空旧输入。

```js
const image = await api("/captcha/image_code", { width: 140, height: 48, length: 4 })
const imageSource = image.data
```

## 发送短信

`POST /captcha/sms_code`

sms_type 支持 Register、Login、TwoFactor、Modify。绑定结构要求提交 image_code。成功后启动倒计时，避免重复发送。

```js
await api("/captcha/sms_code", { sms_type: "Login", phone, image_code: imageCode })
```

## 提交手机号和短信码

`POST /oauth2/login_by_code`

按字符串读取验证码，保留前导零。服务按手机号与验证码匹配，再加载用户。

```js
const login = await api("/oauth2/login_by_code", {
  login_type: "eta_sms_service", phone, code: smsCode, app_id: appId
})
authorization = login.authorization
```

## 联调要点

需要指定应用的未登录请求可以在请求头携带 X-App-Id。短信接口会实际发信，请使用已配置的测试渠道。业务通知另见短信模块。
