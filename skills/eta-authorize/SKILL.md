---
name: eta-authorize
description: 在前端项目中实现权限配置、资源授权、数据范围与 auth2role。用于对接 Eta 后端的 /permission/query、/auth2role/query、/auth2role/create。
---

# 数据权限与资源授权

先确认资源、授权对象和操作位。回显已有关系后计算变化，验证不同角色的实际可见范围。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

permission 保存资源过滤规则。auth2role 通过 from_id 指向资源或权限记录，通过 to_id 指向授权对象。授权回调在服务查询时组合过滤条件。操作值采用位标记，读取 1、编辑 2、删除 4、创建 8、使用 16。

## 按表查询权限规则

`POST /permission/query`

tb_name 使用数据库表名。检查结果中的 filters 与 recursive_filters，分别对应普通过滤与递归条件。

```js
await api("/permission/query", {
  "filters": [
    {
      "column": "tb_name",
      "operator": "=",
      "value": "t_dictionary"
    }
  ]
})
```

## 查看角色已获授权

`POST /auth2role/query`

结合来源表解释 from_id。菜单授权指向菜单记录，数据规则授权可以指向 permission 记录，auth_table 表示规则作用的业务表。

```js
await api("/auth2role/query", {
  "filters": [
    {
      "column": "to_id",
      "operator": "=",
      "value": "ROLE_ID"
    }
  ],
  "columns": [
    "id",
    "from_id",
    "to_id",
    "from_table",
    "to_table",
    "auth_table",
    "auth_type"
  ]
})
```

## 将菜单读取权限授予角色

`POST /auth2role/create`

先在测试应用创建菜单和角色，再使用它们各自的 ID。字段方向与项目授权测试一致。

```js
await api("/auth2role/create", {
  data: [{
    from_id: menuId, from_table: "t_menu",
    to_id: roleId, to_table: "t_role",
    auth_table: "t_menu", auth_type: 1
  }]
})
```

使用属于该角色的测试账号调用 /menu/my_menu 核对。另一类场景是给角色分配数据过滤规则，此时 from_table 为 t_permission，from_id 是规则 ID，auth_table 指向实际业务表。

## 检查请求上下文

`GET /authorize/check` 通过响应头返回当前用户与应用标识。该接口不返回资源权限清单。跨域场景需由网关允许读取对应响应头。

```js
const response = await fetch(baseURL + "/authorize/check", {
  headers: { Authorization: authorization }
})
if (response.ok) {
  const currentUser = response.headers.get("X-User-Id")
  const currentApp = response.headers.get("X-App-Id")
}
```

## 联调要点

按权限位判断展示状态时可用 (authType & 1) !== 0 判断读标志。实际访问结果由服务端决定。排查数据不可见时分别检查成员关系、资源授权和业务筛选。
