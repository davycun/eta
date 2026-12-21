# 角色与用户关系

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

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

删除用户角色关系不会删除角色定义。完成分配后还需要核对[资源授权](../authorize/readme.md)和[菜单](../menu/readme.md)。

## 源码入口

[role/entity.go](../../../pkg/module/authorize/role/entity.go) · [user2role/entity.go](../../../pkg/module/user/user2role/entity.go) · [role/init.go](../../../pkg/module/authorize/role/init.go)
