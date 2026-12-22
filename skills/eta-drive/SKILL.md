---
name: eta-drive
description: 在前端项目接入 Eta Drive 我的文件、团队目录、与我共享、分页搜索、新建目录、重命名、移动、继承权限、授权和撤权。用于 /drive 下的目录共享、文件复制、递归删除、上传、秒传、分片续传、下载和预览。
---

# Eta Drive

先读[分步指南](references/readme.md)，按场景查阅[15 项接口契约](references/api.md)及[Go 业务绑定边界](references/development.md)。

复用前端项目的 Eta 客户端和登录态。缺少配置时确认 API 基址和 APP。除上传字节外均使用 POST JSON，Authorization 原样使用当前用户登录返回的 authorization，检查 HTTP 和 success 后解包 result。不要将开发凭据写进前端。只在获授权的环境执行实际写入。

1. 打开个人视图时调用 `api("/drive/query", {view:"personal"})`。首次调用会创建个人根目录，使用返回的 parent_id 新建子目录。另有 team 和 shared 两个视图。共享项可能没有可见父路径。
2. 进入目录调用 `api("/drive/query", {view:"children", parent_id:row.id, keyword:"", page_num:1, page_size:20})`。按 data 渲染、total 分页，切换搜索词后重置页码。type 1 为目录，2 为文件。所有 ID 保持字符串。
3. 按以下请求写入。操作后重新查询，使用服务端实际名称、ID 和 updated_at。409 表示版本冲突，刷新后由用户确认。403 不自动重试。
4. 验证普通用户看不到未授权项、移动失败时列表保持原状、撤权后刷新权限。不要通过通用授权接口或物理文件 ID 绕过 Drive。

```js
if (!parentId) throw new Error("请选择父目录")
const created = await api("/drive/create", {
  data: [{ type: 1, parent_id: parentId, name: "资料" }]
})
const folder = created.data[0]
await api("/drive/update", {
  data: [{ id: folder.id, updated_at: folder.updated_at, name: "项目资料" }]
})
```

仅管理员明确创建团队根目录时省略 parent_id。更新只允许 name、parent_id、inherit_auth，分别对应重命名、移动、切换继承。移动要求对象和源目录 Edit、目标目录 Create，扩大权限还需 Admin。修改继承需 Admin。批量提交每行最新版本。条件更新作用于全部匹配项，限定父目录并确认影响范围，例如：

```js
await api("/drive/update_by_filters", {
  filters: [{column:"parent_id", operator:"=", value:parentId},
            {column:"name", operator:"=", value:"项目资料"}],
  data: {name:"归档资料"}
})
```

授权需对象 Admin。主体表为 t_user、t_role 或 t_department。使用实际选择的主体 ID。权限位 Read 1、Edit 2、Delete 4、Create 8、Usage 16，Admin 31。授权替换完整直接权限，撤权保留继承和其他来源的权限。

```js
const target = {id: row.id, to_table: "t_user", to_id: userId}
await api("/drive/grant", {...target, auth_type: 17})
// 用户确认取消共享后单独执行
await api("/drive/revoke", target)
```

## 上传和访问

1. 从个人根目录响应或用户选中的目录获取 parent_id。按原文件字节计算 SHA-256，POST /drive/upload/init，传 parent_id、name、size、sha256。reused 已写入，直接取 drive_id。不要为试探文件是否存在而初始化。
2. ordinary 使用 /drive/upload，查询参数传 parent_id、name 和 sha256，正文直接发送 File。multipart 保存 task_id，按服务器 part_size 从 1 编号切片，向 /drive/upload/part 传 parent_id、task_id、part_number。两者均使用 application/octet-stream，保留 Authorization。
3. 以 APP、用户、目录和文件元数据隔离本地进度。恢复时向 /drive/upload/progress 提交 parent_id 和 task_id，按 received 补片。以相同参数调用 /drive/upload/complete。若已有 drive_id 则停止上传。409 先回查，410 重新初始化，503 先确认是否已写入。普通上传和秒传重复提交会新建文件。
4. 保存 drive_id，使用服务端实际名称刷新目录。Drive 内下载调用 api("/drive/access", {id: row.id, purpose: "download"})，预览传 preview。默认自动选址，必要时传 mode 为 proxy。按返回地址访问，过期重新申请，禁止向第三方传 Eta 凭据。验证只读用户无法秒传或下载，撤权后无法继续上传。

## 复制与删除

- 复制文件用 api("/drive/copy", {id: row.id, parent_id: target.id})，可传 name。取 result 解包后的 data[0]，副本继承目标目录权限。重试会再次复制。
- 用户确认后调用 api("/drive/delete", {data: [{id: row.id, updated_at: row.updated_at}]})。非空目录必须明确确认全部后代都要删除才传顶层 recursive: true。禁止自动升级递归或删除根目录。
- /drive/delete_by_filters 仅在用户明确授权批量范围时使用，传 filters 和可选 recursive。条件只筛选起始项。任一子项缺少 Delete 整批失败。409 刷新并重新确认。删除使原 drive_id 失效，可能影响合同附件，物理内容及其他副本保留。

业务附件预览和下载通过业务自己的授权接口完成，不将临时 URL 存为附件标识。

详见[独立接口参考](references/api.md)及[调用示例](references/examples.md)。
