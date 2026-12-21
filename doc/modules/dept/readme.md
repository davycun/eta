# 部门与组织树

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

部门通过 parent_id 表达上下级。列表有独立授权回调，查询结束后 TreeResult 将已有记录组装为树。用户与部门通过 user2dept 建立多对多关系。

## 组织选择器

`POST /department/list`

从 result.data 开始递归读取 children，叶子节点可能省略 children。with_tree 仅重组返回记录，分页截断可能导致缺少父节点。

```js
await api("/department/list", {
  "with_tree": true,
  "columns": [
    "id",
    "parent_id",
    "name",
    "display_order"
  ]
})
```

## 增加子部门

`POST /department/create`

namespace、name 必填。创建根节点时省略 parent_id。重新查询父节点所在树。

```js
await api("/department/create", {
  "data": [
    {
      "namespace": "demo",
      "name": "巡检一组",
      "parent_id": "PARENT_ID",
      "display_order": 10
    }
  ]
})
```

## 分配成员

`POST /user2dept/create`

post 是任职信息。查询部门成员可在 /user/list 的 extra.user2dept_filters 中按 to_id 过滤。

```js
await api("/user2dept/create", {
  "data": [
    {
      "from_id": "USER_ID",
      "to_id": "DEPT_ID",
      "post": "巡检员",
      "is_main": false,
      "is_manager": false
    }
  ]
})
```

## 联调要点

当前部门与部门归属是两种操作。前者使用[个人中心](../user/readme.md)切换，后者写入关系表。历史记录有独立前缀 /department_history。

## 源码入口

[dept/entity.go](../../../pkg/module/dept/entity.go) · [dept_srv/init.go](../../../pkg/module/dept/dept_srv/init.go) · [user2dept/entity.go](../../../pkg/module/user/user2dept/entity.go)
