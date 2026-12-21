# 应用与成员

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

应用记录连接平台用户与业务数据库。首次迁移时，应用表为空才创建默认应用。user2app 以用户为起点、应用为终点，保存默认应用及应用管理员标记。

## 应用选择器

`POST /app/query`

选择后将记录 id 用作登录的 app_id。列表只取展示字段。

```js
await api("/app/query", {
  "columns": [
    "id",
    "name",
    "logo",
    "slogan"
  ],
  "page_size": 20,
  "auto_count": true
})
```

## 查看用户的应用关系

`POST /user2app/query`

用 to_id 与应用列表关联。id 是关系记录本身的标识。

```js
await api("/user2app/query", {
  "filters": [
    {
      "column": "from_id",
      "operator": "=",
      "value": "USER_ID"
    }
  ],
  "columns": [
    "id",
    "from_id",
    "to_id",
    "is_default",
    "is_manager"
  ]
})
```

## 新增应用成员

`POST /user2app/create`

在成员管理页先检查是否已有关系。成功后重查成员列表。

```js
await api("/user2app/create", {
  "data": [
    {
      "from_id": "USER_ID",
      "to_id": "APP_ID",
      "is_default": false,
      "is_manager": false
    }
  ]
})
```

## 联调要点

应用数据库配置由后台管理员维护。已有应用新增业务表时参考[迁移指南](../migration/readme.md)，切换应用后重新加载应用相关状态。

## 源码入口

[app/entity.go](../../../pkg/module/app/entity.go) · [app_srv/callbacks_migrate.go](../../../pkg/module/app/app_srv/callbacks_migrate.go) · [user2app/entity.go](../../../pkg/module/user/user2app/entity.go)
