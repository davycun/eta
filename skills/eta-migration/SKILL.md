---
name: eta-migration
description: 在前端项目中实现Eta 本地库、应用库与 ES 结构迁移管理。用于对接 Eta 后端的 /app/query、/app/migrate。
---

# 应用迁移与数据库归属

生成显式选择应用和存储类型的管理流程。拒绝空选择，显示目标列表。不得把迁移作为页面启动副作用。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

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

仅在 ES 环境执行。完成后如需同步已有数据，参考数据同步。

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
