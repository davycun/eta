# Drive 接口草案

[模块入口](readme.md) · [需求总览](../readme.md) · [任务清单](tasks.md)

以下接口尚未发布。通用操作沿用 [Eta 参数约定](../../doc/api.md)，所有操作按[权限矩阵](permissions.md#操作校验)校验。

## 通用接口

复用[框架自动注册的 POST 接口](../../pkg/core/controller/registry.go)。下表以 `/drive` 为 `BaseUrl`，列出计划发布的接口。

| 业务场景 | 框架方法 | 接口路径 |
| --- | --- | --- |
| 按 `parent_id` 查询目录下的文件和子目录 | `Query` | `/drive/query` |
| 新建目录 | `Create` | `/drive/create` |
| 按记录重命名或移动文件或目录 | `Update` | `/drive/update` |
| 按条件批量修改文件或目录 | `UpdateByFilters` | `/drive/update_by_filters` |

上传使用 [File 服务](../file/api.md)，Drive 仅处理目录关联和访问申请。通用更新与条件更新应遵循相同的业务校验和权限规则。

## 前端示例

沿用[前端请求函数](../../doc/client.md)。parentId、folderType 和 row 由调用方提供，目录枚举值待确定。下例展示计划中的参数形状。

```js
const page = await api("/drive/query", {
  filters: [{ column: "parent_id", operator: "=", value: parentId }],
  columns: ["id", "updated_at", "name", "type"],
  page_num: 1, page_size: 20, auto_count: true
})
const items = page.data ?? []

await api("/drive/create", {
  data: [{ parent_id: parentId, type: folderType, name: "会议资料" }]
})

await api("/drive/update", {
  data: [{ id: row.id, updated_at: row.updated_at, name: "会议纪要.pdf" }]
})
```

条件修改使用 filters 加单个 data 对象。后端必须在权限过滤后统计和分页，写入前校验目标和字段。不能通过通用写入任意绑定或替换 file_id。

## 获取访问地址

前端以登录身份提交 `t_drive.id` 和访问用途。Drive 校验权限后由服务端读取 `file_id`，调用 [File 签发函数](../file/api.md#业务模块签发)。前端使用返回的完整 URL，无需传递登录凭据给内容接口或第三方存储。以下为下载交互示例，专用路由和字段待定。

```js
const access = await api("/drive/access", { id: row.id, purpose: "download" })
window.location.assign(access.url)
```

地址失效时重新向 Drive 申请。
