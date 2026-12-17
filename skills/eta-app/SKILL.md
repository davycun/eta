---
name: eta-app
description: 在前端项目中实现应用选择、多应用成员与 user2app。用于对接 Eta 后端的 /app/query、/user2app/query、/user2app/create。
---

# 应用与成员

应用选择器只读取展示列。区分成员关系 ID 与应用 ID，切换后隔离旧应用的页面缓存。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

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

应用数据库配置由后台管理员维护。已有应用新增业务表时参考迁移指南，切换应用后重新加载应用相关状态。
