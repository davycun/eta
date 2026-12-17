---
name: eta-role
description: 在前端项目中实现角色维护、用户角色分配和 user2role。用于对接 Eta 后端的 /role/create、/user2role/create、/user2role/query。
---

# 角色与用户关系

从关联记录回填角色选择。计算新增、保留、移除三组，取消分配只针对关系记录。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

角色把多位用户与相同的权限配置关联起来。user2role 记录用户到角色的关系，auth2role 则描述哪些资源授予了角色。

## 创建角色

`POST /role/create`

namespace 和 name 必填。用 /role/query 按 namespace 和 name 查到角色 ID。

```js
await api("/role/create", {
  "data": [
    {
      "namespace": "demo",
      "category": "运维",
      "name": "巡检员"
    }
  ]
})
```

## 分配角色

`POST /user2role/create`

同一对起点与终点存在唯一索引。批量保存前先对比新旧选择。

```js
await api("/user2role/create", {
  "data": [
    {
      "from_id": "USER_ID",
      "to_id": "ROLE_ID"
    }
  ]
})
```

## 查询已分配角色

`POST /user2role/query`

将返回的 to_id 列表用于角色复选框回显。取消分配时针对关系记录 id 操作。

```js
await api("/user2role/query", {
  "filters": [
    {
      "column": "from_id",
      "operator": "=",
      "value": "USER_ID"
    }
  ]
})
```

## 联调要点

删除用户角色关系不会删除角色定义。完成分配后还需要核对资源授权和菜单。
