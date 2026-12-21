# 图形验证码与短信登录

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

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

需要指定应用的未登录请求可以在请求头携带 X-App-Id。短信接口会实际发信，请使用已配置的测试渠道。业务通知另见[短信模块](../sms/readme.md)。

## 源码入口

[captcha/dto.go](../../../pkg/module/user/login/captcha/dto.go) · [captcha/service.go](../../../pkg/module/user/login/captcha/service.go) · [oauth2/login_code.go](../../../pkg/module/user/login/oauth2/login_code.go)
