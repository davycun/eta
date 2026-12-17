---
name: eta-optlog
description: 在前端项目中实现操作日志、请求追踪和审计列表。用于对接 Eta 后端的 /optlog/query。
---

# 操作日志

按请求标识或操作者检索。展示摘要及详情，日志中可能有隐私字段，复制和导出前脱敏。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

日志中间件按配置记录操作，读取时经过专用授权回调。req_id 关联请求，req_uri 表示路径，opt_user_id 与 opt_dept_id 描述操作者，rs_status 和 latency 用于分析结果。

## 定位一次请求

`POST /optlog/query`

从问题反馈或服务日志取得请求标识。对照发生时间和路径确认是否同一次请求。

```js
await api("/optlog/query", {
  "filters": [
    {
      "column": "req_id",
      "operator": "=",
      "value": "REQUEST_ID"
    }
  ],
  "columns": [
    "req_id",
    "req_uri",
    "opt_time",
    "rs_status",
    "latency"
  ]
})
```

## 查看某用户最近操作

`POST /optlog/query`

默认先展示概要。详情页按需读取 opt_category、opt_target、rs_remark 等字段。

```js
await api("/optlog/query", {
  "filters": [
    {
      "column": "opt_user_id",
      "operator": "=",
      "value": "USER_ID"
    }
  ],
  "order_by": [
    {
      "column": "opt_time",
      "asc": false
    }
  ],
  "page_size": 20,
  "page_num": 1
})
```

## 联调要点

查不到记录时检查当前应用、日志采集范围和读取权限。导出排障信息前移除个人信息和业务请求内容。
