# File HTTP API 参考

[上传步骤](readme.md) · [浏览器代码](examples.md) · [业务附件集成](development.md) · [OpenAPI 3.0.3](../../../openapi/openapi.json)

| 目标 | 接口 | 成功后看什么 |
| --- | --- | --- |
| 已知文件在普通上传阈值内 | [POST /file/upload](#普通上传) | 保存 file_id |
| 判断能否秒传或需要分片 | [POST /file/upload/init](#初始化上传) | 按 mode 选择下一步 |
| 传送一片 | [POST /file/upload/part](#上传单片) | 确认 part_number |
| 恢复任务或确认合并结果 | [POST /file/upload/progress](#查询上传进度) | 跳过 received 中的片，已有 file_id 就结束 |
| 合并所有片 | [POST /file/upload/complete](#完成分片上传) | 保存 file_id |
| 获取代理文件内容 | [GET /file/content](#读取文件内容) | 读取二进制 |
| 检查代理地址与文件长度 | [HEAD /file/content](#读取文件响应头) | 读取响应头 |

## 调用约定

- 路径均相对 Eta API 基址，包含部署时的代理前缀。curl 示例使用不带末尾斜杠的 `ETA_BASE_URL` 和登录返回的 `ETA_AUTHORIZATION`。无需在前端配置存储密钥。
- 五个上传接口都是专用接口。沿用[公共响应约定](../../api.md)，不接受通用实体的 data、filters、排序或分页。JSON 请求体使用对象，按示例字段名各传一次，未知字段会被拒绝。二进制请求直接发送字节。查询参数值须 URL 编码。
- 上传需要有效的 APP 登录上下文。File 不另设角色或业务数据范围过滤。任务按 APP、创建用户和 File 直传入口隔离，管理员也不能代办其他用户的任务。Drive 任务不能在这里续传。
- `file_id` 是物理文件 ID，`task_id` 是临时任务 ID，均按字符串传递。业务新增附件时还须校验业务写权限和 File 绑定资格。下载和预览由业务接口另行授权。File 没有按任意 ID 换取链接的公共接口。

## 返回模型

### 上传响应

上传接口成功时返回 HTTP 200 和 application/json。以下字段只读。错误时先检查 HTTP 状态和字符串 code，勿把缺失的 success 当作成功。

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| code | string | 否 | 成功为 `"200"`。下文列出的控制器错误码是 HTTP 状态的十进制字符串 |
| success | boolean | 失败省略 | 成功为 true。失败时 false 因 omitempty 被省略 |
| message | string | 否 | 成功为 ok，失败时为原因提示 |
| result | object | 失败省略 | 成功时见各接口 G 节。失败不返回 null 或空对象 |

例如未提供登录凭据时返回 HTTP 401。

```json
{"code":"401","message":"非法访问"}
```

### 文件结果

普通上传成功、初始化命中秒传和分片合并成功共用以下 result。所有字段均会返回，均不允许 null。

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| mode | string | 否 | ordinary 为完整文件上传成功，reused 为秒传成功，completed 为分片合并成功 |
| file_id | string | 否 | 当前 APP 内的物理文件标识。同内容去重后可能与已有文件相同 |
| name | string | 否 | 本次提交的文件名，分片取初始化时的名称 |
| size | integer | 否 | 文件总字节数，允许 0 |
| sha256 | string | 否 | 整文件摘要，64 位小写十六进制 |
| extension | string | 可为空串 | 按本次文件名提取的小写扩展名，包含点，无扩展名时为 "" |
| mime_type | string | 否 | 按内容识别的媒体类型，剥离 charset 等参数，与上传时的 Content-Type 无关 |

### 上传计划

初始化返回 ordinary 或 multipart 时，以及查询进度时使用此 result。字段只读，不返回 null。这里的 ordinary 只表示需要上传，**没有 file_id 时尚未完成**。

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| mode | string | 否 | ordinary 待上传，multipart 待传片或合并，completed 已合并 |
| name | string | 否 | 初始化时的文件名 |
| size | integer | 否 | 整文件字节数 |
| sha256 | string | 否 | 初始化提交的整文件摘要，转为小写 |
| task_id | string | ordinary 省略 | 本次分片任务 ID |
| part_size | integer | ordinary 省略 | 每片字节数，默认 5 MiB，末片取剩余长度 |
| part_count | integer | ordinary 省略 | 总片数，size 除以 part_size 向上取整 |
| part_concurrency | integer | ordinary 省略 | 建议并发数，默认 3 |
| expires_at | integer | ordinary 省略 | Unix 毫秒，表示 UTC 时间点，无时区字符串。任务默认有效 24 小时 |
| received | array<integer> | 可省略 | 已确认的片号，升序、从 1 开始。尚无分片和已完成时均省略。仅在 multipart 下将缺失视为空数组 |
| file_id | string | 未完成省略 | 仅进度查询返回 completed 时出现。进度结果不含 extension、mime_type |

## 普通上传

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 普通上传 |
| 接口描述 | 一次发送完整文件，直接获取 file_id |
| 请求路径 | /file/upload |
| 请求方式 | POST |
| Content-Type | application/octet-stream |
| 认证要求 | 当前用户登录凭据 |
| 权限要求 | 当前 APP 登录用户，无额外角色要求 |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入当前登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/octet-stream |
| Content-Length | integer | 是 | 完整文件字节数，浏览器发送 File 或 Blob 时自动设置 |

### C. Path Parameters

无。

### D. Query Parameters

每个参数传一次。重复时控制器读取第一个值。

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| name | string | 是 | 无 | 单个文件名，不允许空白名、路径分隔符、NUL、换行、单点或双点 |
| sha256 | string | 否 | 空串 | 整文件的 64 位十六进制摘要，大小写均可。省略或空串跳过客户端摘要比对 |

### E. Request Body

完整文件的原始字节。允许零字节文件，但仍须符合类型和大小策略。没有 JSON 字段。示例正文为三个字节 abc，不带换行。

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "ordinary",
    "file_id": "101",
    "name": "hello.txt",
    "size": 3,
    "sha256": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
    "extension": ".txt",
    "mime_type": "text/plain"
  }
}
```

### G. 响应字段说明

顶层见[上传响应](#上传响应)。result 为[文件结果](#文件结果)，mode 固定为 ordinary，必有 file_id。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 名称、媒体类型、长度、大小、类型策略或摘要错误 | 核对原始字节及普通上传阈值 |
| 401 | "401" | 登录凭据缺失或失效 | 重新登录原 APP |
| 503 | "503" | 提交结果待确认 | 用相同摘要重新检查可否复用 |
| 500 | "500" | 存储写入、上传记录或结果读取失败 | 核对服务配置及上传结果，避免盲目重试 |

### I. 业务逻辑说明

默认允许不超过 50 MiB 的文件，另受最大大小和 MIME 白名单约束。服务端流式写入候选对象，计算摘要，在当前 APP 按摘要和长度去重。元数据和上传记录同事务写入。失败或命中已有文件时尝试清理候选对象，提交结果不明时保留待核实。重复上传可能复用物理文件，但每次成功都会新增上传记录。

### J. 调用示例

发送三个字节 abc。上传本地文件时将最后一行改为 `--data-binary @hello.txt`。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/file/upload?name=hello.txt" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/octet-stream" \
  --data-binary 'abc'
```

## 初始化上传

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 初始化上传 |
| 接口描述 | 按文件摘要和大小决定秒传、普通上传或分片 |
| 请求路径 | /file/upload/init |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前用户登录凭据 |
| 权限要求 | 当前 APP 登录用户，无额外角色要求 |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入当前登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

发送单个 JSON 对象。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| name | string | 是 | 无 | 否 | 非空文件名，限制同普通上传的 name |
| size | integer | 是 | 无 | 否 | 整文件字节数，0 至 2⁶³−2，受服务端大小上限约束 |
| sha256 | string | 是 | 无 | 否 | 完整文件的 64 位十六进制摘要，接受大小写，不能传单片摘要 |

```json
{
  "name": "sample.bin",
  "size": 53477376,
  "sha256": "71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5"
}
```

### F. Response

HTTP 200，application/json。按 mode 区分以下三种结果。

**multipart**　保存任务并开始传片。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "multipart",
    "name": "sample.bin",
    "size": 53477376,
    "sha256": "71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5",
    "task_id": "501",
    "part_size": 5242880,
    "part_count": 11,
    "part_concurrency": 3,
    "expires_at": 1893456000000
  }
}
```

**ordinary**　以 hello.txt 为例，还需调用普通上传。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "ordinary",
    "name": "hello.txt",
    "size": 3,
    "sha256": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
  }
}
```

**reused**　当前用户已有合格记录，可直接使用文件 ID。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "reused",
    "file_id": "101",
    "name": "hello.txt",
    "size": 3,
    "sha256": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
    "extension": ".txt",
    "mime_type": "text/plain"
  }
}
```

### G. 响应字段说明

顶层见[上传响应](#上传响应)。ordinary 和 multipart 返回[上传计划](#上传计划)。reused 返回[文件结果](#文件结果)。仅 multipart 有 task_id，仅 reused 有 file_id。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 缺少字段、大小或摘要非法、复用时类型受限或分片配置无效 | 核对 JSON、整文件字节数和摘要 |
| 401 | "401" | 登录凭据缺失或失效 | 重新登录原 APP |
| 500 | "500" | 配置加载、查重、写任务或复用记录失败 | 核对服务配置及上传结果，避免盲目重试 |

### I. 业务逻辑说明

先检查当前用户是否在本 APP 有同内容的独立直传记录。命中时校验类型并写入新的上传记录。仅有 Drive 记录或知道摘要不能秒传。未命中时按阈值分流，普通计划不建任务，分片计划保存目标存储及参数。重复 init 可能创建新任务，断点恢复请查 progress。

### J. 调用示例

示例使用[分片指南](readme.md#分片上传)中的 51 MiB 全零文件。实际调用请替换为所选文件的信息。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/file/upload/init" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"name":"sample.bin","size":53477376,"sha256":"71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5"}'
```

## 上传单片

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 上传单片 |
| 接口描述 | 为已初始化的任务写入指定片号的字节 |
| 请求路径 | /file/upload/part |
| 请求方式 | POST |
| Content-Type | application/octet-stream |
| 认证要求 | 当前用户登录凭据 |
| 权限要求 | 仅任务创建用户，同 APP、同直传入口，管理员无例外 |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入当前登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/octet-stream |

### C. Path Parameters

无。

### D. Query Parameters

每个参数传一次。重复时控制器读取第一个值。

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| task_id | string | 是 | 无 | 非空，取 init 返回的 multipart 任务 ID |
| part_number | integer | 是 | 无 | 非空十进制整数，范围 1 至该任务的 part_count |

### E. Request Body

当前片的原始字节，无 JSON 包装。第 n 片从 (n−1) × part_size 开始，长度为 min(part_size, size−起点)。多一个或少一个字节都会失败。不要把整文件摘要作为分片正文。

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "part_number": 1
  }
}
```

### G. 响应字段说明

顶层见[上传响应](#上传响应)。

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| result.part_number | integer | 否 | 本次已确认的片号，不代表整文件完成 |

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 片号或长度非法、媒体类型错误、任务已完成或大小策略变化 | 按计划重新切片，已完成则查进度 |
| 401 | "401" | 登录凭据缺失或失效 | 重新登录原 APP |
| 404 | "404" | 任务不存在、已清理或归属不匹配 | 核对 APP、用户、上传入口和任务 ID |
| 410 | "410" | 任务仍存在但已过期 | 清除本地任务并重新初始化 |
| 409 | "409" | 同片号已有不同内容 | 原片不会被覆盖，核对文件或新建任务 |
| 503 | "503" | 提交结果待确认 | 先查 progress，确认已提交的结果 |
| 500 | "500" | 存储写入、确认或临时片清理失败 | 保留任务 ID，服务恢复后先查进度 |

### I. 业务逻辑说明

允许乱序和并发。先锁定任务登记临时对象，再写入字节并计算片摘要，最后锁定任务确认进度。相同片号和内容可重复提交，新片才刷新过期时间。冲突或失败时尝试释放临时对象，未清理的对象保留清理依据。成功后继续传下一片，全部确认后调用 complete。

### J. 调用示例

将 ETA_TASK_ID 设为 init 返回的字符串。下面仅演示默认 5 MiB 计划的第一片，其余各片按实际计划调整偏移和长度。

```bash
dd if=sample.bin of=part-1.bin bs=5242880 count=1
curl --fail-with-body -X POST "$ETA_BASE_URL/file/upload/part?task_id=$ETA_TASK_ID&part_number=1" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/octet-stream" \
  --data-binary @part-1.bin
```

## 查询上传进度

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 查询上传进度 |
| 接口描述 | 查看已确认的片号或取回已完成的 file_id |
| 请求路径 | /file/upload/progress |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前用户登录凭据 |
| 权限要求 | 仅任务创建用户，同 APP、同直传入口，管理员无例外 |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入当前登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

发送单个 JSON 对象。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| task_id | string | 是 | 无 | 否 | 非空，仅接受本用户在当前 APP 的 File 直传任务 ID |

```json
{
  "task_id": "501"
}
```

### F. Response

HTTP 200，application/json。任务进行中时，下例已接收第 1、2、4 片。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "multipart",
    "name": "sample.bin",
    "size": 53477376,
    "sha256": "71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5",
    "task_id": "501",
    "part_size": 5242880,
    "part_count": 11,
    "part_concurrency": 3,
    "expires_at": 1893456000000,
    "received": [
      1,
      2,
      4
    ]
  }
}
```

合并已完成，直接取 file_id。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "completed",
    "name": "sample.bin",
    "size": 53477376,
    "sha256": "71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5",
    "task_id": "501",
    "part_size": 5242880,
    "part_count": 11,
    "part_concurrency": 3,
    "expires_at": 1893456000000,
    "file_id": "102"
  }
}
```

### G. 响应字段说明

顶层见[上传响应](#上传响应)。result 为[上传计划](#上传计划)，mode 只会是 multipart 或 completed。先判断 mode 再读取 received。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 任务 ID 缺失、结构无效或任务元数据异常 | 检查 task_id，持续失败联系服务端 |
| 401 | "401" | 登录凭据缺失或失效 | 重新登录原 APP |
| 404 | "404" | 任务不存在、已清理或归属不匹配 | 核对 APP、用户、上传入口和任务 ID |
| 410 | "410" | 任务仍存在但已过期 | 清除本地任务并重新初始化 |
| 500 | "500" | 配置或任务读取失败 | 保留任务 ID，服务恢复后先查进度 |

### I. 业务逻辑说明

按任务归属读取已提交的快照，不写数据、不续期、可重复调用。并发传片尚未确认时不会出现在 received。列表已齐仍须调用 complete。完成后即使临时片已清理，也可在任务有效期内查询结果。

### J. 调用示例

将 ETA_TASK_ID 设为上次保存的字符串任务 ID。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/file/upload/progress" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data "{\"task_id\":\"$ETA_TASK_ID\"}"
```

## 完成分片上传

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 完成分片上传 |
| 接口描述 | 校验并合并全部分片，返回文件结果 |
| 请求路径 | /file/upload/complete |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前用户登录凭据 |
| 权限要求 | 仅任务创建用户，同 APP、同直传入口，管理员无例外 |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入当前登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

发送单个 JSON 对象。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| task_id | string | 是 | 无 | 否 | 非空，仅接受本用户在当前 APP 的 File 直传任务 ID |

```json
{
  "task_id": "501"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "completed",
    "file_id": "102",
    "name": "sample.bin",
    "size": 53477376,
    "sha256": "71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5",
    "extension": ".bin",
    "mime_type": "application/octet-stream"
  }
}
```

### G. 响应字段说明

顶层见[上传响应](#上传响应)。result 为[文件结果](#文件结果)，mode 固定为 completed。没有 task_id 或分片列表。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 请求无效、类型或大小不符、合并校验失败 | 检查整文件摘要，摘要不符需新建任务 |
| 401 | "401" | 登录凭据缺失或失效 | 重新登录原 APP |
| 404 | "404" | 任务不存在、已清理或归属不匹配 | 核对 APP、用户、上传入口和任务 ID |
| 410 | "410" | 任务仍存在但已过期 | 清除本地任务并重新初始化 |
| 409 | "409" | 尚未收到所有分片 | 查进度并补齐缺片后再次合并 |
| 503 | "503" | 提交结果待确认 | 先查 progress，确认已提交的结果 |
| 500 | "500" | 读取分片、写入存储、提交或读取结果失败 | 保留任务 ID，服务恢复后先查进度 |

```json
{
  "code": "409",
  "message": "分片缺失或内容冲突"
}
```

### I. 业务逻辑说明

持有任务行锁，按片号顺序读取，校验单片和整文件并去重。文件、上传记录和任务结果在同一事务提交，完成时刷新结果保留期限。并发或重复完成同一有效任务复用 file_id，不新增上传记录。缺片可补传，摘要冲突导致任务失效。提交后清理临时片，清理失败可后续重试。

### J. 调用示例

将 ETA_TASK_ID 设为所有片都已确认的任务 ID。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/file/upload/complete" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data "{\"task_id\":\"$ETA_TASK_ID\"}"
```

## 内容读取

先向 Drive 或合同等业务接口申请地址。下文只适用于返回的 Eta 代理 URL。若返回第三方存储直签 URL，按原地址和对应存储协议访问。相对路径需拼上含代理前缀的 Eta 基址。示例中 `ETA_CONTENT_URL` 表示已经拼好的地址，含临时 token，勿写入日志或提交到仓库。

## 读取文件内容

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 读取文件内容 |
| 接口描述 | 使用业务签发的临时地址获取原始文件字节 |
| 请求路径 | /file/content |
| 请求方式 | GET |
| Content-Type | 请求无，成功响应为 application/octet-stream |
| 认证要求 | URL 中的临时 token。登录凭据不能替代 |
| 权限要求 | 签发方先核验记录、附件和用途。按令牌绑定的 APP 和文件读取，管理员也须持有效令牌 |
| 接口状态 | 已验证完整读取及本地单范围读取 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Range | string | 否 | 例如 bytes=0-1，位置从 0 起、两端均包含。可定位流支持范围，其他流可能返回完整内容 |

无需发送 Authorization、APP ID 或 Content-Type。

### C. Path Parameters

无。

### D. Query Parameters

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| token | string | 是 | 无 | 只能出现一次且非空，保持签发 URL 的编码。敏感，默认有效 300 秒，可配置 |

不要附加 file_id、drive_id 或 purpose。请求参数不能改变签发目标或用途。

### E. Request Body

无。

### F. Response

HTTP 200 返回完整字节。示例文件内容为 abc。

```http
HTTP/1.1 200 OK
Content-Type: application/octet-stream
Content-Length: 3
Content-Disposition: attachment
Cache-Control: private, no-store
Referrer-Policy: no-referrer
X-Content-Type-Options: nosniff

abc
```

可定位流请求 `Range: bytes=0-1` 的响应节选如下。

```http
HTTP/1.1 206 Partial Content
Content-Range: bytes 0-1/3
Content-Length: 2
Content-Type: application/octet-stream

ab
```

### G. 响应字段说明

无 JSON 字段。以下为成功响应的 HTTP 头。

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| Content-Type | string | 否 | application/octet-stream，预览用途也按二进制返回 |
| Content-Length | integer | 常规成功响应有值 | 当前返回的字节数，单范围响应只计算选中部分 |
| Content-Disposition | string | 否 | attachment，未指定下载文件名 |
| Cache-Control | string | 否 | private, no-store |
| Referrer-Policy | string | 否 | no-referrer |
| X-Content-Type-Options | string | 否 | nosniff |
| Accept-Ranges | string | 可省略 | 可定位流可返回 bytes |
| Content-Range | string | 可省略 | 单范围响应给出起止位置和总大小 |

### H. 错误处理

没有 Eta 业务错误码。按 HTTP 状态处理，不要对错误正文调用 JSON 解析。

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 401 | 无 | token 缺失、重复、无效、到期，或 Redis 不可用 | 向原业务重新申请，持续失败检查 Redis |
| 403 | 无 | 令牌绑定的 APP 加载失败或不匹配 | 核对签发环境及 APP 状态 |
| 404 | 无 | 文件元数据、存储实例或对象无法打开 | 由服务端检查文件关联和存储 |
| 416 | 无 | 可定位流的范围请求无法满足 | 去掉 Range 或修正区间 |
| 503 | 无 | APP 数据库连接不可用 | 服务恢复后重试，到期则重新申请 |

### I. 业务逻辑说明

每次请求均校验临时授权，按授权绑定的 APP 查找物理文件并打开存储对象。只读，不写业务记录。有效期内允许重复和并发读取，不续期。读取中断时核对长度，确认支持范围后再尝试断点下载。 已签发链接在业务撤权后可能继续有效至到期。preview 与 download 当前均返回附件，不提供格式转换或内联渲染保证。

### J. 调用示例

```bash
curl --fail --output hello.txt "$ETA_CONTENT_URL"
# 仅对支持范围读取的文件尝试，检查响应是否为 206
curl --fail --range 0-1 --output first-two.bin "$ETA_CONTENT_URL"
```

## 读取文件响应头

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 读取文件响应头 |
| 接口描述 | 检查临时地址是否有效，读取文件长度等元数据 |
| 请求路径 | /file/content |
| 请求方式 | HEAD |
| Content-Type | 请求无，成功响应为 application/octet-stream |
| 认证要求 | URL 中的临时 token。登录凭据不能替代 |
| 权限要求 | 签发方先核验记录、附件和用途。按令牌绑定的 APP 和文件读取，管理员也须持有效令牌 |
| 接口状态 | 已验证普通 HEAD |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Range | string | 否 | 可定位流按区间计算响应头。查询完整文件长度时省略。HEAD 范围请求实现待验证 |

无需发送 Authorization、APP ID 或 Content-Type。

### C. Path Parameters

无。

### D. Query Parameters

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| token | string | 是 | 无 | 只能出现一次且非空，保持签发 URL 的编码。敏感，默认有效 300 秒，可配置 |

不要附加 file_id、drive_id 或 purpose。请求参数不能改变签发目标或用途。

### E. Request Body

无。

### F. Response

HTTP 200，只返回响应头，无正文，也没有 JSON 对象。

```http
HTTP/1.1 200 OK
Content-Type: application/octet-stream
Content-Length: 3
Content-Disposition: attachment
Cache-Control: private, no-store
Referrer-Policy: no-referrer
X-Content-Type-Options: nosniff
```

### G. 响应字段说明

无 JSON 字段。以下为成功响应的 HTTP 头。

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| Content-Type | string | 否 | application/octet-stream，描述 GET 的媒体类型 |
| Content-Length | integer | 常规成功响应有值 | 对应 GET 的字节数，HEAD 本身没有正文 |
| Content-Disposition | string | 否 | attachment，未指定下载文件名 |
| Cache-Control | string | 否 | private, no-store |
| Referrer-Policy | string | 否 | no-referrer |
| X-Content-Type-Options | string | 否 | nosniff |
| Accept-Ranges | string | 可省略 | 可定位流可返回 bytes |
| Content-Range | string | 可省略 | 单范围响应给出起止位置和总大小 |

### H. 错误处理

没有 Eta 业务错误码。按 HTTP 状态处理，失败时也没有正文。

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 401 | 无 | token 缺失、重复、无效、到期，或 Redis 不可用 | 向原业务重新申请，持续失败检查 Redis |
| 403 | 无 | 令牌绑定的 APP 加载失败或不匹配 | 核对签发环境及 APP 状态 |
| 404 | 无 | 文件元数据、存储实例或对象无法打开 | 由服务端检查文件关联和存储 |
| 416 | 无 | 可定位流的范围请求无法满足 | 去掉 Range 或修正区间 |
| 503 | 无 | APP 数据库连接不可用 | 服务恢复后重试，到期则重新申请 |

### I. 业务逻辑说明

每次请求均校验临时授权，按授权绑定的 APP 查找物理文件并打开存储对象。只读，不写业务记录。HEAD 也会打开并关闭对象，不会消费 token。成功后可以继续用同一 URL 发 GET。 已签发链接在业务撤权后可能继续有效至到期。查询完整长度请使用普通 HEAD。

### J. 调用示例

```bash
curl --head --fail "$ETA_CONTENT_URL"
```

## 实现与验证依据

“已验证”表示核心请求已通过集成测试。示例中的 ID 和时间已替换。416、部分存储故障和提交结果不明的响应按代码列出，尚未逐一执行 HTTP 故障注入。

[上传路由与响应](../../../pkg/module/file/controller.go) · [分片任务](../../../pkg/module/file/multipart.go) · [合并事务](../../../pkg/module/file/complete.go) · [代理取流](../../../pkg/module/file/access.go) · [上传测试](../../../pkg/module/file/record_test.go) · [内容测试](../../../pkg/module/file/http_test.go) · [APP 隔离测试](../../../pkg/module/file/isolation_test.go)
