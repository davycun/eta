# Drive 目录与共享

[模块首页](readme.md) · [模块索引](../readme.md) · [请求封装](../../client.md) · [权限规则](../../../specs/drive/permissions.md)

Drive 在当前 APP 内管理逻辑文件和目录。同一物理文件的不同逻辑记录有独立权限。前端使用逻辑记录的字符串 ID。除原始字节传输外均使用 POST JSON，附带登录返回的 Authorization。以下示例中的 api 返回已解包的 result。

## 准备客户端

以下代码用于浏览器 ES 模块，按需组合。由项目提供 baseURL（可信 Eta 基址，含前缀且末尾不带斜杠）、authorization、appId、userId。切换用户或 APP 后重新初始化。只读浏览使用本节和下一节即可。下文的新建、修改和删除示例独立执行，避免在页面加载时触发写入。

```js
async function api(path, body) {
  const response = await fetch(baseURL + path, {
    method: "POST",
    headers: { Authorization: authorization, "Content-Type": "application/json" },
    body: JSON.stringify(body)
  })
  return unpack(response)
}
async function unpack(response) {
  const data = await response.json()
  if (!response.ok || !data.success)
    throw Object.assign(new Error(data.message || "Drive 请求失败"), { status: response.status })
  return data.result
}
```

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
  if (!parentId) throw new Error("请先选择父目录")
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

更新、授权和撤权成功后检查 success 即可。400 检查字段、类型和目录层级，401 重新登录，403 提示无权访问或资源不存在，409 表示版本冲突，应刷新并让用户重新确认。JSON 请求体上限 1 MiB。

## 上传、断点恢复与选作附件

baseURL 是不带结尾斜杠的 Eta API 基址，包含部署前缀。authorization 来自当前用户登录。sha256 由调用方对原始字节计算，大文件宜分块计算。用 APP、用户、目录、文件名、大小和摘要共同标识一条本地任务。saveTask 持久化任务 ID，成功后由调用方清除。下面串行发送缺少的分片。

```js
async function sendBytes(path, params, body) {
  const response = await fetch(baseURL + path + "?" + new URLSearchParams(params), {
    method: "POST", body,
    headers: { Authorization: authorization, "Content-Type": "application/octet-stream" }
  })
  return unpack(response)
}

async function uploadDrive(parent_id, file, sha256, taskId, saveTask) {
  const name = file.name
  const plan = taskId
    ? await api("/drive/upload/progress", { parent_id, task_id: taskId })
    : await api("/drive/upload/init", { parent_id, name, size: file.size, sha256 })
  if (plan.drive_id) return plan
  if (plan.mode === "ordinary") {
    return sendBytes("/drive/upload", { parent_id, name, sha256 }, file)
  }
  if (plan.mode !== "multipart" || plan.sha256 !== sha256.toLowerCase() ||
      plan.size !== file.size || plan.name !== name) throw new Error("请核实续传文件")
  const task = { parent_id, task_id: plan.task_id }
  await saveTask(plan.task_id)
  const received = new Set(plan.received || [])
  for (let n = 1; n <= plan.part_count; n++) {
    if (received.has(n)) continue
    const start = (n - 1) * plan.part_size
    await sendBytes("/drive/upload/part", { ...task, part_number: n },
      file.slice(start, start + plan.part_size))
  }
  return api("/drive/upload/complete", task)
}
```

完成后使用返回的 name 和 drive_id 刷新列表。已有文件可直接选择 type 为 2 的 row.id。合同保存该逻辑 ID 时由合同后端核验绑定资格。

### 选择文件并在刷新后继续上传

复用准备客户端、打开文件列表、上传三节中的函数。先在 personal 下找到或手动创建“合同”目录，使用该目录真实 ID，示例为 "102"。页面放置 `<input type="file" id="attachment"><output id="result"></output>`。Web Crypto 需要 HTTPS 或 localhost。默认示例一次性读取整个文件，大文件请传入增量计算整文件 SHA-256 的函数。

```js
async function digest(file) {
  const hash = await crypto.subtle.digest("SHA-256", await file.arrayBuffer())
  return Array.from(new Uint8Array(hash), b => b.toString(16).padStart(2, "0")).join("")
}

async function attach(parentId, file, computeHash = digest) {
  const sha = (await computeHash(file)).toLowerCase()
  const key = JSON.stringify(["eta-drive", baseURL, appId, userId, parentId, file.name, file.size, sha])
  const saved = localStorage.getItem(key)
  try {
    const result = await uploadDrive(parentId, file, sha, saved, id => localStorage.setItem(key, id))
    if (!result.drive_id) throw new Error("结果待确认，请回查目录或任务")
    localStorage.removeItem(key)
    return { drive_id: result.drive_id, name: result.name }
  } catch (error) {
    if (error.status === 410) localStorage.removeItem(key)
    if (error.status === 404 && window.confirm("已核实原目录和账号，确认清除本地任务记录？"))
      localStorage.removeItem(key)
    throw error
  }
}

function bindPicker(parentId) {
  const input = document.querySelector("#attachment")
  const output = document.querySelector("#result")
  input.onchange = async () => {
    const file = input.files[0]
    if (!file) return
    input.disabled = true
    try {
      const attachment = await attach(parentId, file)
      output.textContent = attachment.name + " · " + attachment.drive_id
      // 将 attachment.drive_id 写入合同表单，单独刷新目录
    } catch (error) {
      output.textContent = error.message
    } finally {
      input.disabled = false
      input.value = ""
    }
  }
}
const contracts = home.data.find(row => row.type === 1 && row.name === "合同")
if (contracts) bindPicker(contracts.id)
```

若当前页没有该目录，翻页或使用个人视图的 keyword 查找，再把选中的目录 ID 传给 bindPicker。首次选一个超过阈值且没有复用资格的文件，确认已传几片后刷新。再次选择原文件应先查 progress，再补缺片。403 先检查原目录 Create，409 检查分片冲突，503 先核实结果。普通上传和秒传没有可恢复的任务，超时后先回查目录。

已确定小文件可以直接调用以下函数，跳过摘要计算和 init。选择一种上传方式即可。

```js
async function uploadSmall(parentId, file) {
  return sendBytes("/drive/upload", { parent_id: parentId, name: file.name }, file)
}
```

## 下载与预览

```js
async function openDriveFile(id, purpose = "download") {
  const access = await api("/drive/access", { id, purpose })
  const url = access.url.startsWith("/") ? baseURL + access.url : access.url
  window.location.assign(url)
}
```

代理返回相对路径时按 Eta API 前缀拼接。已配置公开基址或使用存储直连时直接使用完整 URL。不要向存储发送 Eta 登录凭据。传入 preview 可请求预览用途，实际展示取决于响应头及浏览器能力。访问合同附件时改用合同自己的授权接口。

## 复制和删除文件

row 是已选文件行，targetFolder 是已选目标目录。

```js
const copied = await api("/drive/copy", { id: row.id, parent_id: targetFolder.id })
const fileCopy = copied.data[0]
if (window.confirm("确认删除副本 " + fileCopy.name + "？")) {
  await api("/drive/delete", { data: [{ id: fileCopy.id, updated_at: fileCopy.updated_at }] })
}
```

## 删除非空子目录

folder 是刚查询到的子目录行。根目录不能删除。

```js
if (window.confirm("永久删除该目录及全部子项？引用这些文件的业务可能无法再访问附件。")) {
  await api("/drive/delete", {
    data: [{ id: folder.id, updated_at: folder.updated_at }],
    recursive: true
  })
}
```

完成后重新查询父目录。409 时先重新核对目录和版本。条件删除示例见[复制与删除](api.md#复制与删除)。
