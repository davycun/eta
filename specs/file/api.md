# File 接口草案

[模块入口](readme.md) · [需求总览](../readme.md) · [任务清单](tasks.md)

已实现 File 的统一上传接口、Go 服务和 GET、HEAD 取流。三张内部表均不开放自动 CRUD。

## 绑定附件

合同等业务无需重复实现上传。前端选择 File 上传后提交 `file_id`，或者通过 Drive 选择、上传后提交 `drive_id`。业务后端在新增或修改合同前检查写权限和新增关联的来源资格，批量请求也要覆盖。下面演示直接引用 File。

```go
// addedIDs 来自服务端对比新旧附件得到的新增 ID 集合
if err := file.CheckUploadPermission(c, addedIDs); err != nil {
    return err
}
```

函数在当前 APP 校验每个 ID 对应的物理记录与当前用户的上传记录，重复 ID 合并检查，空列表代表没有新增附件。无权时返回 `file.ErrUploadPermission`。已有附件按合同授权预览和下载，其他合同读者无需自行再上传。Drive 方案见[目录上传](../drive/api.md#目录上传)。

## 服务端上传

业务接口先验证当前用户对目标记录的写权限。以下示例中，`c` 为当前请求的 `*ctx.Context`，`src` 为文件流。业务方应直接保存服务端返回的 ID。

```go
// authorizedID 只能来自服务端已鉴权的来源记录。无复用依据时传空字符串。
id, err := file.TryReuse(c, authorizedID, digest, size)
if err != nil {
    return err
}
if id == "" {
    id, err = file.Upload(c, name, size, digest, src)
    if err != nil {
        return err
    }
}
contract.AttachmentID = id
```

TryReuse 成功时会写入上传记录，原函数未传文件名时名称为空。需记录原始名称的接入方应使用 InitUpload。Upload 接受空摘要，始终计算 SHA-256，传入摘要时额外核对。分步提交时由业务模块校验来源和绑定资格，File 不强制上传凭证。禁止把任意客户端 ID 当作 authorizedID。

### 上传异常

- 请求中断或校验失败时，调用方不得绑定附件。普通上传使用每次独立的对象键，数据库明确拒绝写入时尝试清理该键。
- 当 `errors.Is(err, file.ErrCommitUncertain)` 成立时，服务端无法确认提交结果。调用方可重传相同内容，不能自行删除对象或使用尚未确认的文件 ID。详见[失败恢复](design.md#一致性与失败恢复)。

## APP 配置

在 [Storage 多实例](storage.md#多实例配置) 中指定 default_code 和 instances。为 File 分配私有目录或 Bucket，禁止和旧 Storage HTTP 服务、其他 APP 或 Web 静态目录共用位置。代码要求命名实例，部署方负责路径隔离。切换默认实例时须保留旧编码和位置。

File 使用 setting 的 `setting_file_category` 和 `setting_file_name`。下例演示带反向代理前缀的部署。类型白名单和文件大小上限只在显式配置时生效。

```json
{
  "public_base_url": "https://example.org/eta",
  "access_token_ttl_seconds": 300,
  "direct_ttl_seconds": 300,
  "upload_threshold_bytes": 52428800,
  "part_size_bytes": 5242880,
  "part_concurrency": 3,
  "upload_ttl_seconds": 86400,
  "max_size_bytes": 104857600,
  "allowed_mime_types": ["image/png", "application/pdf"]
}
```

未设 public_base_url 时返回站点根路径下的相对地址。反向代理应去除配置中的前缀再转发到 Eta，访问日志应省略查询串。两个有效期独立，缺省或零值取 300 秒，负值拒绝。直连还受存储服务自身限制。

## 业务模块签发

调用方先按业务记录鉴权，再把当前 APP 上下文、从该记录取得的文件 ID、用途及访问方式传给 File。下面为 Go 调用示意。

```go
// 直接依赖 File，已校验合同下载权限和附件归属
access, err := file.IssueAccessURL(c, attachment.FileID, file.Download, file.Auto)
```

依赖 Drive 的合同使用 [Drive 内部签发函数](../drive/api.md#内部签发函数)，前端始终调用合同接口。

模式参数支持 `Auto`（默认）、`Proxy`、`Direct`。强制直连不可用时返回错误，不回退到代理。返回字段为 `url`、`mode`（proxy 或 direct）和 `expires_at`。用途支持 file.Download、file.Preview。代理响应统一使用附件下载，Local 支持 Range。前端只使用返回的完整地址，不自行构造签名或持久化 URL。驱动选择见[访问矩阵](design.md#签发模式)。

| 请求 | 凭据和结果 |
| --- | --- |
| 业务模块的访问申请 | 业务登录凭据和业务记录 ID。业务模块调用上述 Go 函数，返回临时 URL |
| `GET /file/content?token=<temporary-token>` | 只接受查询参数中的临时 Token，[有效期](design.md#有效期配置)内可复用同一 URL，每次校验后返回二进制流。无效时拒绝，不能回退到登录态 |
| 直接请求 OSS 等预签名 URL | 原样使用 URL，不附加 Eta 登录 Token，由存储服务返回内容 |

## File 上传接口

均使用 POST 和当前登录用户的 Authorization。JSON 请求使用 application/json，二进制请求使用 application/octet-stream，直接传文件或分片字节。普通上传需要 Content-Length，浏览器发送 File 时会自动设置。成功时读取 Eta 响应的 result。

| 路径 | 输入 | 成功结果 |
| --- | --- | --- |
| `/file/upload/init` | JSON 字段 name、size（字节）、sha256（整文件十六进制摘要） | ordinary、multipart 或 reused。只有当前用户在本 APP 有该内容的独立直传记录才能直接秒传 |
| `/file/upload` | 查询参数 name、可选 sha256，正文为普通文件 | 文件信息 |
| `/file/upload/part` | 查询参数 task_id、part_number（从 1 开始），正文为分片 | 已确认的 part_number |
| `/file/upload/progress` | JSON 字段 task_id | 任务计划和已确认编号 received，已完成时包含 file_id |
| `/file/upload/complete` | JSON 字段 task_id | 文件信息，重复完成同一任务返回原结果 |

文件信息包含 `file_id`、`name`、`size`、`sha256`、`extension`、`mime_type` 和 `mode`。不返回存储路径。普通上传可直接调用，超出阈值须走初始化和分片流程。初始化不接受客户端指定授权来源、用户或目标。未命中和无复用权返回相同传输指引。

```js
// base 为 Eta API 前缀，authorization 来自当前登录态
async function uploadFile(base, authorization, source, sha256) {
  async function post(route, body, binary = false) {
    const response = await fetch(base + "/file/upload" + route, {
      method: "POST",
      headers: {
        Authorization: authorization,
        "Content-Type": binary ? "application/octet-stream" : "application/json"
      },
      body: binary ? body : JSON.stringify(body)
    })
    const data = await response.json()
    if (!response.ok || !data.success) throw new Error(data.message)
    return data.result
  }
  const plan = await post("/init", {name: source.name, size: source.size, sha256})
  if (plan.mode === "reused") return plan
  if (plan.mode === "ordinary") {
    return post("?" + new URLSearchParams({name: source.name, sha256}), source, true)
  }
  // 实际项目在此保存 task_id。断点恢复时改用 /progress 返回的计划
  await resumeParts(source, plan, (task_id, part_number, blob) =>
    post("/part?" + new URLSearchParams({task_id, part_number}), blob, true))
  return post("/complete", {task_id: plan.task_id})
}
```

下文给出 resumeParts。上传完成后，合同表单只需携带返回的 file_id 和业务需要的显示名称。普通上传及成功的秒传每次调用各记录一次，分片上传按任务记录一次。

## 分片调用示例

业务接口在每次请求中校验当前身份和目标权限，再构造同一个稳定的 target，例如 `"drive:" + folderID`。以下调用分属不同请求。AuthorizedFileID 只能来自服务端已授权的复用来源，没有依据时留空。

```go
plan, err := file.InitUpload(c, file.UploadRequest{
    Target: target, Name: name, Size: size, SHA256: digest,
    AuthorizedFileID: authorizedID,
})
```

| mode | 调用方处理 |
| --- | --- |
| reused | 已授权的复用命中，使用 file_id |
| ordinary | 在业务上传接口中调用 file.Upload |
| multipart | 保存 task_id，按 part_size 切片，用 part_concurrency 控制前端并发 |
| completed | 使用已完成的 file_id，避免重复创建业务关联 |

```go
// 当前用户恢复任务，前端核对 name、size、sha256 后跳过 received 中的编号
progress, err := file.UploadProgress(c, target, taskID)

// 上传第 n 片，传入这一个分片的原始二进制流
err = file.UploadPart(c, target, taskID, n, body)

// 完成前再次校验目标权限，成功后由业务保存文件关联
fileID, err := file.CompleteUpload(c, target, taskID)
```

前端可按如下方式并发补传。sendPart 是业务项目提供的上传函数，参数依次为任务 ID、分片编号和 Blob。每次请求等待服务端确认，失败后重新查询进度。expires_at 为 Unix 毫秒。

```js
async function resumeParts(source, plan, sendPart) {
  const done = new Set(plan.received ?? [])
  let next = 1
  async function worker() {
    while (next <= plan.part_count) {
      const n = next++
      if (done.has(n)) continue
      const start = (n - 1) * plan.part_size
      await sendPart(plan.task_id, n, source.slice(start, start + plan.part_size))
    }
  }
  await Promise.all(Array.from({length: Math.min(plan.part_concurrency, plan.part_count)}, worker))
}
```

缺片返回 `ErrMissingParts`，同编号不同内容返回 `ErrPartConflict`，过期返回 `ErrUploadExpired`。过期任务已被回收或摘要错误时重新初始化。分片或完成提交响应不确定时先查询进度，再决定是否重试。前端只保存业务返回的标识和进度，不保存临时存储键。
