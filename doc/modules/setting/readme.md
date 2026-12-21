# 应用设置

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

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

`namespace`、`category` 和 `name` 仅在创建时写入。按 ID 更新和按条件更新都会保留原值，即使 `columns` 显式包含这些字段。修改配置内容时只需提交相应的定位条件、版本信息和 `content`。配置管理页面应区分平台设置与业务自定义设置。

## 源码入口

[setting/entity.go](../../../pkg/module/setting/entity.go) · [setting_srv/service_callback.go](../../../pkg/module/setting/setting_srv/service_callback.go) · [ecf/entity_config.go](../../../pkg/eta/ecf/entity_config.go)
