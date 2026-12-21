# 操作日志

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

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

## 源码入口

[optlog/init.go](../../../pkg/module/optlog/init.go) · [optlog/entity.go](../../../pkg/module/optlog/entity.go) · [middleware/init.go](../../../pkg/eta/middleware/init.go)
