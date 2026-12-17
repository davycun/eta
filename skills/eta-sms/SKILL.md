---
name: eta-sms
description: 在前端项目中实现业务短信、短信任务及接收目标。用于对接 Eta 后端的 /sms/send_verify_code、/sms_task/query、/sms_target/query。
---

# 业务短信与发送记录

先核对测试通道及模板，明确发送操作会产生外部副作用。区分已提交与已送达，禁止自动重复发信。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

业务验证码接口生成六位数字，组装接收目标并交给短信提供方。短信任务与目标分别保存在 sms_task、sms_target 对应的实体中。短信登录有专门的验证码流程。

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
