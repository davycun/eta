# 业务短信与发送记录

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

业务验证码接口生成六位数字，组装接收目标并交给短信提供方。短信任务与目标分别保存在 sms_task、sms_target 对应的实体中。短信登录有专门的[验证码流程](../captcha/readme.md)。

## 发送业务验证码

`POST /sms/send_verify_code`

需要已配置短信服务和获准的测试手机号。phone、content 都有必填校验。使用渠道模板时还可按供应商要求提供 template_key、template_code、template_param 和 sign_name。

```js
await api("/sms/send_verify_code", {
  phone, content: "您正在申请导出，验证码为：{code}"
})
```

## 查看任务

`POST /sms_task/query`

用于任务管理页。按任务 ID 查看接收目标，避免把发送请求被接受当作最终送达。

```js
await api("/sms_task/query", {
  "columns": [
    "id",
    "status",
    "target_total",
    "send_reason"
  ],
  "page_size": 10
})
```

## 按任务查看目标

`POST /sms_target/query`

展示当前任务的目标记录。业务验证码请求能否关联任务取决于实际发送实现。

```js
await api("/sms_target/query", {
  "filters": [
    {
      "column": "task_id",
      "operator": "=",
      "value": "TASK_ID"
    }
  ],
  "columns": [
    "id",
    "task_id",
    "template_code"
  ]
})
```

## 联调要点

前端不应记录验证码值。联调前确认模板及渠道可用，避免在刷新或自动重试逻辑中触发真实短信。

## 源码入口

[sms/dto.go](../../../pkg/module/sms/dto.go) · [sms_srv/controller.go](../../../pkg/module/sms/sms_srv/controller.go) · [sms_srv/service_callback.go](../../../pkg/module/sms/sms_srv/service_callback.go)
