# Drive 目录与共享

[模块首页](readme.md) · [模块索引](../readme.md) · [请求封装](../../client.md) · [权限规则](../../../specs/drive/permissions.md)

Drive 在当前 APP 内管理逻辑文件和目录。同一物理文件的不同逻辑记录有独立权限。前端使用逻辑记录的字符串 ID。所有请求使用 POST JSON，附带登录返回的 Authorization。以下示例中的 api 返回已解包的 result。

当前开放查询、新建目录、按记录更新、按条件更新、授权和撤权。Drive 上传、复制、删除、下载及预览尚未开放。

## 打开文件列表

```js
const home = await api("/drive/query", { view: "personal" })
const teams = await api("/drive/query", { view: "team" })
const shared = await api("/drive/query", { view: "shared" })

async function children(parentId, keyword = "", page = 1) {
  return api("/drive/query", {
    view: "children", parent_id: parentId, keyword,
    page_num: page, page_size: 20
  })
}
```

首次访问 personal 自动创建个人根目录。home.parent_id 是个人根目录 ID。team 列出可见团队根目录，shared 列出直接共享给本人的项目。仅 children 接受并要求 parent_id。打开共享目录时直接传该行 id，面包屑从当前入口开始。

结果中的 data 是当前页，total 为授权及搜索过滤后的总数。每行含 id、name、type、updated_at 和 inherit_auth。type 为 1 表示目录，2 表示文件。keyword 在当前层级按名称做字面子串搜索。页码从 1 开始，每页默认 20，最大 200。目录优先，同类型按名称、ID 排序。

## 新建与移动

```js
async function mkdir(parentId, name) {
  const result = await api("/drive/create", {
    data: [{ parent_id: parentId, type: 1, name }]
  })
  return result.data[0]
}
const drafts = await mkdir(home.parent_id, "草稿")
const archive = await mkdir(home.parent_id, "归档")
await api("/drive/update", {
  data: [{
    id: drafts.id, updated_at: drafts.updated_at,
    parent_id: archive.id, name: "历史草稿"
  }]
})
const refreshed = await children(archive.id)
```

每次创建一个目录。只有 APP 管理员可以省略 parent_id 或传空字符串创建团队根目录，普通新建按钮应先确认已选中父目录。名称冲突时服务端自动编号，如“合同 (2).pdf”。按记录更新支持多条不同修改，必须携带每行最新的 updated_at。成功后重新查询列表。

| 修改字段 | 校验 |
| --- | --- |
| name | 对象 Edit |
| parent_id | 对象及源目录 Edit、目标目录 Create，扩大继承权限时还需对象 Admin |
| inherit_auth | 对象 Admin，false 中断继承 |

## 条件更新

```js
await api("/drive/update_by_filters", {
  filters: [
    { column: "parent_id", operator: "=", value: archive.id },
    { column: "name", operator: "=", value: "历史草稿" }
  ],
  data: { name: "已归档草稿" }
})
```

仅支持 parent_id、name、type 的非空等值条件，每列最多一次，多项取交集。禁止空条件。条件更新作用于所有匹配行，与页面大小无关。两种更新均逐项鉴权，任一项失败整批回滚。

## 授权与撤权

```js
async function share(id, userId) {
  return api("/drive/grant", {
    id, to_table: "t_user", to_id: userId, auth_type: 17
  })
}
async function revoke(id, userId) {
  return api("/drive/revoke", { id, to_table: "t_user", to_id: userId })
}
```

to_table 支持当前 APP 的用户 t_user、角色 t_role、部门 t_department。两项操作均要求对象 Admin。auth_type 是完整权限位组合，Read 1、Edit 2、Delete 4、Create 8、Usage 16。17 允许查看和使用文件，31 是 Admin。再次授权会替换同一主体的直接权限，撤权后仍可能通过父目录或组织关系获得访问权。个人根目录保留所有者 Admin。

更新、授权和撤权成功后检查 success 即可。400 检查字段、类型和目录层级，401 重新登录，403 提示无权访问或资源不存在，409 表示版本冲突，应刷新并让用户重新确认。请求体上限 1 MiB。
