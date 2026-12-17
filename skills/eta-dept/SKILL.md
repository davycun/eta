---
name: eta-dept
description: 在前端项目中实现部门树、组织选择器、用户部门关联。用于对接 Eta 后端的 /department/list、/department/create、/user2dept/create。
---

# 部门与组织树

先确认完整树或分支加载需求。区分 parent_id 和成员关系 to_id，处理叶子节点与无权限空树。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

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

当前部门与部门归属是两种操作。前者使用个人中心切换，后者写入关系表。历史记录有独立前缀 /department_history。
