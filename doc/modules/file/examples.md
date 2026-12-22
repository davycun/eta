# 浏览器上传与续传

[分步操作指南](readme.md) · [接口参数](api.md) · [业务绑定](development.md)

下面的 JavaScript 按顺序放在同一个浏览器模块中。只做普通上传时复制前两段即可。示例不依赖第三方库，使用登录用户的凭据。所有成功路径都返回字符串 file_id。

## 1. 创建上传客户端

baseURL 包含 Eta 的部署前缀。authorization 原样传登录返回值。调用方传入当前 APP 和用户的字符串 ID，用于隔离续传记录。切换账号时重新创建客户端。

```js
function fileClient(baseURL, authorization, appId, userId) {
  if (!baseURL || !authorization || !appId || !userId) throw new Error("缺少服务地址或登录信息")
  const base = baseURL.replace(/\/+$/, "")
  async function post(action, params, bytes) {
    const binary = bytes !== undefined
    const query = binary ? "?" + new URLSearchParams(params) : ""
    const response = await fetch(base + "/file/upload" + action + query, {
      method: "POST",
      headers: {
        Authorization: authorization,
        "Content-Type": binary ? "application/octet-stream" : "application/json"
      },
      body: binary ? bytes : JSON.stringify(params)
    })
    const data = await response.json()
    if (!response.ok || !data.success) {
      throw Object.assign(new Error(data.message || "上传失败"), { status: response.status })
    }
    return data.result
  }
  async function direct(file, sha256) {
    const params = { name: file.name }
    if (sha256) params.sha256 = sha256
    const result = await post("", params, file)
    if (!result.file_id) throw new Error("缺少 file_id")
    return result.file_id
  }
  return { post, direct, scope: [base, appId, userId] }
}
```

## 2. 直接上传

以下调用中的 baseURL、authorization、appId、userId 由项目提供。file 可取自 `input.files[0]`。使用自动分片时跳过本段的 direct 调用，避免同一文件提交两次。

```js
const client = fileClient(baseURL, authorization, appId, userId)
const file = new File(["abc"], "hello.txt")
const fileId = await client.direct(file)
```

## 3. 自动选择普通上传、秒传或分片

这段代码依赖第 1 段。浏览器 Web Crypto 需要 HTTPS 或 localhost。示例的 digest 会一次性读取整个文件，适合验证流程。生产环境处理大型视频时，通过第三个参数传入增量计算函数，分块读取并返回整个文件的十六进制 SHA-256。

```js
async function digest(file) {
  const hash = await crypto.subtle.digest("SHA-256", await file.arrayBuffer())
  return Array.from(new Uint8Array(hash), b => b.toString(16).padStart(2, "0")).join("")
}

async function upload(client, file, computeHash = digest) {
  const sha256 = (await computeHash(file)).toLowerCase()
  const meta = { name: file.name, size: file.size, sha256 }
  const key = JSON.stringify(["eta-file", ...client.scope, meta])
  const saved = localStorage.getItem(key)
  let plan
  if (saved) {
    try {
      plan = await client.post("/progress", { task_id: saved })
    } catch (error) {
      // 用户核对账号和任务后，再决定是否重建已清理或过期的任务。
      if (error.status === 410) localStorage.removeItem(key)
      if (error.status === 404) error.clearTask = () => localStorage.removeItem(key)
      throw error
    }
  } else {
    plan = await client.post("/init", meta)
  }
  if (plan.sha256 !== sha256 || plan.size !== file.size || plan.name !== file.name)
    throw new Error("文件与任务不匹配")
  if (plan.file_id) {
    localStorage.removeItem(key)
    return plan.file_id
  }
  if (plan.mode === "ordinary") return client.direct(file, sha256)
  const { task_id, part_count, part_size } = plan
  if (plan.mode !== "multipart" || !task_id || !part_count || !part_size)
    throw new Error("分片计划不完整")
  localStorage.setItem(key, task_id)
  const received = new Set(plan.received ?? [])
  for (let n = 1; n <= part_count; n++) {
    if (received.has(n)) continue
    const bytes = file.slice((n - 1) * part_size, n * part_size)
    await client.post("/part", { task_id, part_number: n }, bytes)
  }
  const result = await client.post("/complete", { task_id })
  if (!result.file_id) throw new Error("合并结果待确认，请查询进度")
  localStorage.removeItem(key)
  return result.file_id
}
```

## 4. 从文件选择框上传或恢复

页面放置 `<input type="file" id="attachment">` 和 `<output id="status"></output>`。复用第 1 段和第 3 段函数。请求失败后再次选择相同文件，函数会根据本地任务记录自动查询进度。只保存任务标识和文件信息，登录凭据由现有登录流程管理。

```js
const uploader = fileClient(baseURL, authorization, appId, userId)
const input = document.querySelector("#attachment")
const status = document.querySelector("#status")
input.addEventListener("change", async () => {
  const selected = input.files[0]
  if (!selected) return
  input.disabled = true
  try {
    status.textContent = "上传中"
    const id = await upload(uploader, selected)
    status.textContent = "上传成功，文件 ID 为 " + id
    // 将 id 填入业务表单的附件字段
  } catch (error) {
    status.textContent = error.message
    if (error.clearTask && window.confirm("确认原任务已清理？清除本地记录后可重新选择文件。"))
      error.clearTask()
  } finally {
    input.value = ""
    input.disabled = false
  }
})
```

验证时选一个超过当前阈值且从未上传过的文件。等前几片成功后刷新页面，再选同一个文件。在网络面板应先看到 progress，然后只发送缺少的片，最后调用 complete。再次选择已成功上传的文件可验证 reused 分支。若网络中断发生在合并之后，progress 可能直接返回 file_id。
