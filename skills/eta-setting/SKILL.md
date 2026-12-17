---
name: eta-setting
description: 在前端项目中实现应用设置、配置中心与 JSON 偏好。用于对接 Eta 后端的 /setting/query、/setting/create、/setting/update。
---

# 应用设置

按 namespace、category、name 读取现有值，保留未知配置项。区分首次创建与更新。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

namespace、category、name 定位设置项，content 保存 JSON。写入回调处理缓存和配置变更通知。框架会合并表级设置，自定义设置的语义则由业务代码负责解释。

## 读取列表偏好

`POST /setting/query`

这是应用共享的示例偏好。无记录时前端可使用默认页长 20。

```js
await api("/setting/query", {
  "filters": [
    {
      "column": "namespace",
      "operator": "=",
      "value": "demo"
    },
    {
      "column": "category",
      "operator": "=",
      "value": "ui"
    },
    {
      "column": "name",
      "operator": "=",
      "value": "inspection_list"
    }
  ],
  "columns": [
    "id",
    "updated_at",
    "content"
  ]
})
```

## 首次保存

`POST /setting/create`

content 是对象。该示例不会自动改变所有查询的 page_size，需要页面读取设置并传给查询接口。

```js
await api("/setting/create", {
  "data": [
    {
      "namespace": "demo",
      "category": "ui",
      "name": "inspection_list",
      "content": {
        "page_size": 30,
        "columns": [
          "device_name",
          "outcome"
        ]
      }
    }
  ]
})
```

## 更新内容

`POST /setting/update`

先合并原内容，避免漏掉列配置。保存后重新读取权威值。

```js
await api("/setting/update", { data: [{
  id: row.id, updated_at: row.updated_at,
  content: { ...row.content, page_size: 50 }
}] })
```

## 联调要点

更新回调对部分标识字段有限制。修改配置内容时保留原定位键。配置管理页面应区分平台设置与业务自定义设置。
