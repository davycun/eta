# File 文件上传指南

上传合同附件、图片或视频时，先看业务表要保存什么。保存 `file_id` 就用本页的 File 接口。需要在“我的文件”中展示、共享或选择目录，并保存 `drive_id`，请走 [Drive 上传流程](../drive/examples.md#上传断点恢复与选作附件)。

| 我想做什么 | 第一次请求 | 后续操作 |
| --- | --- | --- |
| [直接上传小文件](#直接上传) | POST /file/upload | 拿到 file_id 即完成 |
| [上传大文件或自动选择方式](#分片上传) | POST /file/upload/init | 按 mode 决定是否发文件、发分片或直接结束 |
| [中断后继续上传](#断点续传) | POST /file/upload/progress | 只补缺少的片，再 complete |
| [绑定合同附件](#上传完成后) | 调用自己的业务接口 | 提交 file_id，由业务后端校验 |

[完整浏览器代码](examples.md) · [七个接口的参数、响应和 curl 示例](api.md) · [Go 后端集成](development.md)

## 上传前准备

1. 准备 Eta API 基址，包含反向代理的路径前缀。下面所有路径都拼在这个基址后。即使实际存储在 MinIO 或 OSS，前端也只向 Eta 上传，无需存储密钥。
2. 用户登录后，每次 POST 都带请求头 `Authorization`，值原样使用登录返回的 `authorization`。整个任务保持同一 APP 和用户。
3. JSON 请求使用 `application/json`。发送文件或分片时使用 `application/octet-stream`，请求体直接放原始字节。不要包装成 FormData、JSON 或 Base64。
4. 检查 HTTP 状态和响应的 `success`。下文除完整响应示例外，只展示 `result` 内的字段。**拿到 file_id 才算完成。task_id 只用于续传和合并。** 两种 ID 都按字符串处理。

## 直接上传

适合确定在普通上传阈值以内的文件，默认不超过 50 MiB（52,428,800 字节）。只需一次请求，可以跳过 init。阈值可配置，不确定时从[分片上传第 1 步](#分片上传)开始。

### 第 1 步　选文件

假设文件为 hello.txt，内容是三个字节 abc。用文件名作为查询参数 name，中文、空格等需要 URL 编码。可选参数 sha256 用于核对整文件内容。

### 第 2 步　发送完整文件

先将 ETA_BASE_URL 设为实际基址（末尾不带斜杠），ETA_AUTHORIZATION 设为当前用户登录凭据。在终端执行以下命令即可发送示例内容。实际文件可把 `--data-binary 'abc'` 换成 `--data-binary @hello.txt`。

```sh
curl --fail-with-body "$ETA_BASE_URL/file/upload?name=hello.txt" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H 'Content-Type: application/octet-stream' \
  --data-binary 'abc'
```

浏览器直接发送 File 或 Blob，由浏览器设置请求长度。其他客户端也应提供准确的 Content-Length。

### 第 3 步　取出文件 ID

```json
{"code":"200","success":true,"message":"ok","result":{"mode":"ordinary","file_id":"101","name":"hello.txt","size":3,"sha256":"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad","extension":".txt","mime_type":"text/plain"}}
```

保存 `result.file_id`，这里是字符串 `"101"`。直接进入[上传完成后](#上传完成后)，不用再调用 complete。

## 分片上传

以一个 51 MiB、每个字节都是 0 的 sample.bin 为例。默认配置下前 10 片各 5 MiB，最后一片 1 MiB。实际分片大小和数量由服务端返回，不能在前端写死。普通上传阈值与业务允许的最大文件大小是两个配置，超过最大限制时分片也无法上传。

### 第 1 步　计算摘要，申请上传计划

读取文件名、总字节数和**完整文件**的 SHA-256 十六进制摘要。发送 `POST /file/upload/init`，请求体为 JSON。示例摘要只适用于上述文件。

```json
{"name":"sample.bin","size":53477376,"sha256":"71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5"}
```

### 第 2 步　检查 result.mode

| mode | 说明 | 接下来做什么 |
| --- | --- | --- |
| reused | 秒传成功，已有 file_id | 保存 file_id，结束上传 |
| ordinary | 服务端要求普通上传，此时还没有 file_id | 按[直接上传](#直接上传)发送整个文件，建议带上 sha256 |
| multipart | 服务端已建立分片任务 | 保存 task_id，继续第 3 步 |

只有当前用户在这个 APP 已有相同内容的 File 直传记录时才可秒传。前端无法通过指定分片大小强制开启分片。下面是 multipart 的 result 示例。

```json
{"mode":"multipart","task_id":"501","name":"sample.bin","size":53477376,"sha256":"71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5","part_size":5242880,"part_count":11,"part_concurrency":3,"expires_at":1893456000000}
```

在发送第一片前，把 task_id 与 APP、用户、文件名、大小和摘要一起保存在本地。expires_at 是 Unix 毫秒时间戳。

### 第 3 步　按计划切片并逐片发送

片号从 **1** 开始。第 n 片取 `file.slice((n - 1) * part_size, n * part_size)`。起点包含在内，终点不包含在内，浏览器会自动截断最后一片。

| 片号 | 请求路径 | 请求体 |
| --- | --- | --- |
| 1 | POST /file/upload/part?task_id=501&part_number=1 | 第 0 到 5,242,879 字节 |
| 2 | POST /file/upload/part?task_id=501&part_number=2 | 第 5,242,880 到 10,485,759 字节 |
| 3 至 10 | 替换 part_number，保持 task_id 不变 | 每片 5,242,880 字节 |
| 11 | POST /file/upload/part?task_id=501&part_number=11 | 最后 1,048,576 字节 |

每次 POST 的 Content-Type 都是 application/octet-stream。第一片成功时返回 `{"part_number":1}`。这只表示该片已接收。可串行上传，做并发时以 part_concurrency 为建议并发数。

### 第 4 步　合并并取得 file_id

所有片上传成功后，发送 `POST /file/upload/complete`，请求体切回 JSON。

```json
{"task_id":"501"}
```

服务端核对各片、总长度和整文件摘要。成功的 result 示例如下。

```json
{"mode":"completed","file_id":"102","name":"sample.bin","size":53477376,"sha256":"71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5","extension":".bin","mime_type":"application/octet-stream"}
```

保存 file_id，清除本地任务。正常上传无需额外查询进度。若 complete 超时，先查进度。在任务有效期内重复完成同一任务会返回相同的 file_id。

## 断点续传

1. 重新选择原文件，按当前 APP、用户和文件信息找到保存的 task_id。先发 `POST /file/upload/progress`，JSON 为 `{"task_id":"501"}`。重新调用 init 可能创建另一项任务。
2. 若已有 file_id，说明合并已成功，直接保存结果。否则核对 name、size 和 sha256，防止把另一个文件续传到原任务。
3. 查看 received。假设返回 `[1,2,4]`，11 片中只需上传第 3 片和第 5 至 11 片。没有 received 字段表示还没有收到分片。
4. 补完后再次调用 complete。默认每成功接收一个新片，任务有效期刷新为 24 小时。查询进度不会续期。

| 遇到的问题 | 如何恢复 |
| --- | --- |
| 401 | 重新登录原 APP 和账号，再查 progress |
| 404 / 410 | 核对任务所属用户、APP 和入口。任务已过期或已清理时移除本地记录并重新 init |
| 409 | 先查 progress。缺片就补片。同一片号已写入不同内容时需新建任务 |
| 400 | 核对大小、类型、片号和摘要。合并时整文件摘要不符会使任务失效，重新计算后再 init |
| 503 或网络超时 | 分片先查 progress。普通上传没有 task_id，可带整文件摘要调用 init 确认能否复用，避免盲目重发 |

## 上传完成后

例如合同表单把 `{"file_id":"102","name":"sample.bin"}` 作为附件提交给自己的业务接口，具体字段由业务定义。业务后端先验证合同写权限，再用 `file.CheckUploadPermission` 校验新增的 ID。上传本身不会创建合同或 Drive 目录项。

下载或预览时，前端向合同接口申请限时 URL。合同后端按业务权限签发。保存长期关联时使用 file_id，临时 URL 到期后再申请。详见[业务附件集成](development.md)。
