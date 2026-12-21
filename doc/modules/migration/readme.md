# 应用迁移与数据库归属

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

启动时执行本地库迁移。应用、用户等平台表位于本地库，未声明 Located 的表默认属于应用库。应用迁移按应用记录加载数据库连接，再依次处理迁移回调和目标存储。

## 核对目标应用

`POST /app/query`

先确认返回记录与目标环境一致。迁移会修改数据库，请只在维护流程中执行。

```js
await api("/app/query", {
  "columns": [
    "id",
    "name"
  ],
  "filters": [
    {
      "column": "name",
      "operator": "=",
      "value": "测试应用"
    }
  ]
})
```

## 迁移单个应用的数据库

`POST /app/migrate`

用实际 ID 替换 APP_ID。成功时 result.data 是已处理的应用 ID 列表。

```js
await api("/app/migrate", {
  "app_ids": [
    "APP_ID"
  ],
  "dbs": [
    "db"
  ]
})
```

## 仅处理 ES 结构

`POST /app/migrate`

仅在 ES 环境执行。完成后如需同步已有数据，参考[数据同步](../reload/readme.md)。

```js
await api("/app/migrate", {
  "app_ids": [
    "APP_ID"
  ],
  "dbs": [
    "es"
  ]
})
```

## 联调要点

app_ids 为空会加载全部应用。dbs 为空会进入数据库和 ES 两条处理路径。提交前校验两组选项，失败后核对已处理的应用再重试。

## 源码入口

[migrator/migrator_local.go](../../../pkg/eta/migrator/migrator_local.go) · [migrator/migrate_app.go](../../../pkg/eta/migrator/migrate_app.go) · [app_srv/service.go](../../../pkg/module/app/app_srv/service.go) · [entity/table.go](../../../pkg/core/entity/table.go)
