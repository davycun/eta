# File HTTP 参考

[模块首页](readme.md) · [调用示例](examples.md) · [上传控制器](../../../pkg/module/file/controller.go)

上传均使用 POST，要求当前用户 Authorization。仅 JSON 接口使用 application/json，二进制接口直接发送原始字节。无路径参数。成功读取 result，失败检查 HTTP 状态和 code。

| 路径 | 请求参数 | 成功结果与重试 |
| --- | --- | --- |
| /file/upload | Query 必填 name，可选 sha256。Body 为 application/octet-stream，需要已知长度 | FileResult。普通上传，超时先核对结果，不能依赖重试不产生新上传记录 |
| /file/upload/init | JSON 必填 name 字符串、size 字节整数、sha256 十六进制字符串 | 返回 Plan 或命中复用返回 FileResult。重复初始化可能创建新任务 |
| /file/upload/part | Query 必填 task_id 字符串、part_number 整数，从 1 到 part_count。Body 为 application/octet-stream | 返回 part_number。重试须使用原片字节，不可换内容 |
| /file/upload/progress | JSON 必填 task_id 字符串 | 只读 Plan，恢复时按 received 补片 |
| /file/upload/complete | JSON 必填 task_id 字符串 | FileResult。合并并校验，已完成任务沿用同一 file_id |

name 是文件名，不允许目录路径。sha256 为完整文件的 64 位十六进制摘要。task_id 受 APP、用户和上传入口约束。默认普通上传阈值 50 MiB，使用实际返回的计划决定传输方式。

## 返回模型

| 字段 | 类型 | 含义 |
| --- | --- | --- |
| mode | string | ordinary 普通上传，multipart 分片，reused 已复用，completed 已完成 |
| file_id | string | FileResult 必有，任务完成后 Plan 也可携带 |
| name / sha256 | string | 文件名、内容摘要 |
| size | integer | 完整文件字节数 |
| extension / mime_type | string | FileResult 的小写扩展名及媒体类型 |
| task_id | string | 分片任务标识 |
| part_size / part_count / part_concurrency | integer | 每片字节、总片数、建议并发度。最后一片可短于 part_size |
| received | integer[] | 已收到的片号，缺失按空数组处理 |
| expires_at | integer | 分片任务过期时间，Unix 毫秒。与签名地址的时间字段格式不同 |

普通上传示例为 POST /file/upload?name=hello.txt，Body 是三个字节 abc。返回示意如下。

```json
{"code":"200","success":true,"message":"ok","result":{"mode":"ordinary","file_id":"101","name":"hello.txt","size":3,"sha256":"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad","mime_type":"text/plain; charset=utf-8","extension":".txt"}}
```

失败示例：

```json
{"code":"409","message":"分片缺失或内容冲突"}
```

400 核对文件大小、类型、名称和摘要，401 重新登录，404 核对任务、用户和入口，409 查询进度，410 重新初始化，503 提交结果待确认时先核对进度，500 保留诊断信息。不要记录完整签名链接。

## 内容读取

GET 或 HEAD /file/content?token={临时令牌}。由业务接口给出完整地址，不附加登录头、APP 或 file_id。GET 返回内容字节，HEAD 只返回头。有效期内可重复读取，支持请求范围时处理 206。401 或 403 向原业务接口重新申请，404 核对文件，503 稍后重试。直签地址按存储服务协议读取。内容响应不使用 JSON 信封。

只有当前 APP 用户已有独立直传记录，才能仅凭摘要复用该文件。Drive 上传产生的业务记录不授予此资格，Drive 任务 ID 也不能在本组接口续传。
