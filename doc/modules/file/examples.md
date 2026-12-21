# 浏览器上传与续传

[模块首页](readme.md) · [接口参数](api.md) · [业务绑定](development.md)

api 使用登录态发送 JSON，bytes 发送二进制并解包同一响应信封。path 必须指向可信 Eta 服务。file 为浏览器 File 对象，sha256 为调用方按文件字节计算的完整摘要。

```js
async function bytes(path, params, body) {
  const r = await fetch(baseURL + path + "?" + new URLSearchParams(params), {
    method: "POST", body,
    headers: { Authorization: authorization, "Content-Type":"application/octet-stream" }
  })
  const data = await r.json()
  if (!r.ok || !data.success) throw new Error(data.message || "传输失败")
  return data.result
}
async function upload(file, sha256, savedTaskId) {
  const plan = savedTaskId
    ? await api("/file/upload/progress", {task_id:savedTaskId})
    : await api("/file/upload/init", {name:file.name, size:file.size, sha256})
  if (plan.sha256 !== sha256.toLowerCase() || plan.size !== file.size)
    throw new Error("本地文件与任务不匹配")
  if (plan.file_id) return plan.file_id
  if (plan.mode === "ordinary") {
    const f = await bytes("/file/upload", {name:file.name, sha256}, file)
    return f.file_id
  }
  const {task_id, part_size, part_count} = plan
  if (!task_id || !part_count || !part_size) throw new Error("分片计划不完整")
  // 在这里按 APP、用户和摘要保存 task_id，便于断点恢复
  const done = new Set(plan.received ?? [])
  for (let i = 1; i <= part_count; i++) {
    if (done.has(i)) continue
    const chunk = file.slice((i - 1) * part_size, i * part_size)
    await bytes("/file/upload/part", {task_id, part_number:i}, chunk)
  }
  return (await api("/file/upload/complete", {task_id})).file_id
}
```

示例串行发送。提高并发时限制在计划建议范围，避免把整个大文件读进内存。中断后重新选择相同文件并传入已保存的任务 ID。完成后清理本地任务状态。分片上传记录不能作为合同阅读权限。
