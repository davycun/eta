# Drive 接口草案

[模块入口](readme.md) · [需求总览](../readme.md) · [任务清单](tasks.md)

目录、授权、上传和访问地址已接入，参数见 [HTTP 参考](../../doc/modules/drive/api.md)。通用操作沿用 [Eta 参数约定](../../doc/api.md)，所有操作按[权限矩阵](permissions.md#操作校验)校验。

## 通用接口

[专用控制器](../../pkg/module/drive/http.go)注册以下 POST 接口，关闭自动 CRUD。

| 业务场景 | 操作 | 接口路径 |
| --- | --- | --- |
| 按 `parent_id` 查询目录下的文件和子目录 | `Query` | `/drive/query` |
| 新建目录 | `Create` | `/drive/create` |
| 按记录重命名或移动文件或目录 | `Update` | `/drive/update` |
| 按条件批量修改文件或目录 | `UpdateByFilters` | `/drive/update_by_filters` |
| 授权 | Grant | `/drive/grant` |
| 撤权 | Revoke | `/drive/revoke` |

通用更新与条件更新仅可修改 `name`、`parent_id`、`inherit_auth`。按[操作校验](permissions.md#操作校验)逐条逐字段鉴权，任一项失败整批回滚。同名时按[命名规则](database.md#字段与约束)自动编号。

目前 [Go 层](../../pkg/module/drive/directory.go)提供 CreateFolder、Update 和 UpdateByFilters。条件更新支持按父目录、名称、类型组合等值筛选，禁止空条件。HTTP 层严格拒绝不支持的字段和条件。

## 服务端目录查询

以下 Go 调用已实现。调用方从登录上下文传入当前用户和 APP。

```go
home, err := drive.List(c, drive.Query{View: drive.Personal})
if err != nil { return err }
// home.ParentID 可用于在个人根目录下新建目录
folder, err := drive.CreateFolder(c, home.ParentID, "会议资料")
if err != nil { return err }
page, err := drive.List(c, drive.Query{
    View: drive.Children, ParentID: folder.ID,
    Keyword: "纪要", PageNum: 1, PageSize: 20,
})
if err != nil { return err }
// page.Total 是过滤后的总数，page.Data 只包含当前页
```

| View | ParentID | 返回范围 |
| --- | --- | --- |
| drive.Personal | 留空 | 自动创建或打开个人根目录，返回直属子项 |
| drive.Team | 留空 | 可读团队根目录。管理员通过 drive.CreateTeamRoot 创建团队根目录 |
| drive.Shared | 留空 | 直接共享给本人的可读记录，不返回上级目录 ID |
| drive.Children | 必填 | 指定目录的可读直属子项 |

Keyword 在当前视图内按名称做字面子串匹配，百分号和下划线不作通配符。默认第 1 页，每页 20 条，最多 200 条。目录排在文件之前，同类型按名称和 ID 排序。返回项仅含 id、name、type、updated_at、inherit_auth。

## 服务端授权与撤权

[Grant 和 Revoke](../../pkg/module/drive/grant.go)使用登录上下文和逻辑记录 ID。调用者必须拥有该记录的 Admin。个人目录和团队目录使用相同的函数。

```go
// 允许项目组成员在该目录下查看和使用文件
project := drive.Subject{Table: constants.TableRole, ID: roleID}
if err := drive.Grant(c, folderID, project, auth.UsageWithRead); err != nil {
    return err
}
// 将同一条直接授权改为只读
if err := drive.Grant(c, folderID, project, auth.Read); err != nil {
    return err
}
// 撤销这条直接授权
return drive.Revoke(c, folderID, project)
```

用户使用 constants.TableUser，部门使用 constants.TableDept。授权前检查当前 APP 的用户关联或对应角色、部门记录。撤权允许清理已离开的成员。完整规则见[授权维护](permissions.md#授权维护)。见[授权示例](../../doc/modules/drive/examples.md#授权与撤权)。

## 目录上传

已提供 POST `/drive/upload`、`/drive/upload/init`、`/drive/upload/part`、`/drive/upload/progress`、`/drive/upload/complete`。复用 [File 的交互格式](../file/api.md#file-上传接口)，额外传入目标目录。Drive 校验目录权限后直接调用 File 的 Go 函数，使用独立的目标标识，防止通过 File 直传入口跨任务操作。上传成功并建立逻辑记录后返回 `drive_id`。重复完成同一任务不能重复创建逻辑文件。

合同等业务选择该模式时保存 drive_id。建立关联前调用 `drive.CheckFilePermission(c, driveIDs)` 验证来源使用资格。后续访问只按合同授权。

## 前端示例

沿用[前端请求函数](../../doc/client.md)。parentId 和 row 由调用方提供，目录枚举值为 1。完整示例见[前端指南](../../doc/modules/drive/examples.md)。

```js
const page = await api("/drive/query", {
  view: "children", parent_id: parentId, page_num: 1, page_size: 20
})
const items = page.data ?? []

await api("/drive/create", {
  data: [{ parent_id: parentId, type: 1, name: "会议资料" }]
})

await api("/drive/update", {
  data: [{ id: row.id, updated_at: row.updated_at, name: "会议纪要.pdf" }]
})
```

条件修改使用 filters 加单个 data 对象。后端必须在权限过滤后统计和分页，写入前校验目标和字段。不能通过通用写入任意绑定或替换 file_id。

## 获取访问地址

前端以登录身份提交 `t_drive.id` 和访问用途。Drive 校验权限后由服务端读取 `file_id`，调用 [File 签发函数](../file/api.md#业务模块签发)。前端使用返回的完整 URL，无需传递登录凭据给内容接口或第三方存储。以下为下载交互示例。

```js
const access = await api("/drive/access", { id: row.id, purpose: "download" })
window.location.assign(access.url)
```

从 Drive 页面获取的地址到期后重新向 Drive 申请。合同页面始终向合同接口申请，即使数据库保存的是 drive_id。

```js
// 下游业务示例，附件 ID 来自当前合同的附件列表
const access = await api("/contract/attachment/download", {
  contract_id: contract.id,
  attachment_id: attachment.id
})
window.location.assign(access.url)
```

## 内部签发函数

已实现[以下 Go 函数](../../pkg/module/drive/access.go)，仅用于已完成业务鉴权的服务端代码。此函数没有对应的公共签发路由。

```go
func IssueAccessURL(c *ctx.Context, driveID string, purpose file.Purpose, mode file.Mode) (file.Access, error)
```

- Drive 自己的 HTTP 接口先校验 Read、Usage 和数据范围。合同接口先校验合同权限、操作用途及附件归属。两者独立授权，复用同一逻辑文件签发实现。
- 函数保持原用户和 APP 上下文，只在当前 APP 查询逻辑记录。目录、缺失记录及无有效 file_id 的记录均拒绝。将解析得到的 file_id、用途和模式传给 [File 签发函数](../file/api.md#业务模块签发)，原样返回结果或错误。
- 内部函数不调用 Drive HTTP 接口，不要求合同用户拥有 Drive 授权，不查询合同。禁止向客户端提供跳过权限校验的开关。

```go
// 合同服务已按当前 APP 和合同查到附件，并授权本次预览
return drive.IssueAccessURL(c, attachment.DriveID, file.Preview, file.Proxy)
```

直接依赖 File 的合同实现改为调用 `file.IssueAccessURL(c, attachment.FileID, file.Preview, file.Proxy)`。两种实现保持相同的前端合同接口。

## 复制和删除

已接入 /drive/copy、/drive/delete 和 /drive/delete_by_filters，详见[参数与示例](../../doc/modules/drive/api.md#复制与删除)。非空目录必须显式指定 recursive=true，逐项校验全部后代。
