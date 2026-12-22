# File 开发任务

[模块入口](readme.md) · [需求总览](../readme.md) · [开发计划](../plan.md)

## 存储基础层

依据[存储设计](storage.md)，先锁定旧行为，再逐步迁移。

- [x] 补充旧配置、Storage API、公共目录、代理路径和管理员校验的兼容测试。
- [x] 定义驱动与注册工厂，覆盖重复注册、未知驱动及自定义驱动接入。
- [x] 实现 Local 和 S3 流式读写、删除、Stat，通过本地模拟 S3 和 OSS 离线预签名验证。
- [x] 明确实例密钥注入方式，验证配置读取与日志脱敏。
- [x] 通过 setting 支持多实例及旧配置解析，验证切换默认实例、重新解析配置及独立实例间的文件隔离。
- [x] 验证大文件内存占用、取消、路径边界及后台任务调用，逐步迁移 StoreSvc。

- [x] 使用 Silo（MinIO 分支）和阿里云 OSS 验证上传、代理下载、签名直连、到期拒绝、删除及对象不存在的错误映射。
- [x] 使用 APP 库的 Setting 服务验证缓存失效、同名实例隔离与旧版 Local 存储 HTTP 路由。
- [x] 核对通用 /setting 双写与新进程读取行为，按维护者确认保留现有策略。

## File 基础能力

- [x] 新增上传记录表、按用户检查新增附件的函数和统一上传 HTTP 接口，验证跨用户去重、秒传、分片完成幂等、写入失败回滚和跨 APP 隔离。

- [x] 按[数据库设计](database.md)实现实体、EntityConfig、迁移及联合唯一索引，确认 t_file 无通用 API。
- [x] 确认附件绑定和访问权限由各业务入口负责，File 无强制上传凭证或按 ID 签发的公共接口。
- [x] 定稿上传限制、阈值单位及分片任务到期起点。
- [x] 实现服务端[上传和秒传](design.md#文件去重与秒传)，测试并发上传、重复内容、摘要不匹配及开始前取消。
- [x] 通过 Go 调用和请求上下文验证中途取消、流读取异常、数据库拒绝写入及提交回包丢失的补偿行为。
- [ ] 在实际业务上传 HTTP 接口验证客户端断开，完善提交结果不明及删除失败的后续核对与重试。
- [x] 按[上传设计](upload.md)接入 setting 限制和默认参数，覆盖阈值边界、超限、类型检查及配置变更。
- [ ] 确认签发函数签名、路由、直连时效及 Auto 遇到签名执行错误时的处理。
- [x] 实现[三种签发模式](design.md#签发模式)，覆盖默认 Auto、强制 Proxy、Direct 不可用时返回错误及不同驱动和配置组合。
- [x] 实现[受控下载](design.md#文件下载与预览授权)，验证默认 300 秒、自定义有效期、并发复用、到期拒绝及请求参数不能替换文件或 APP。
- [x] 使用两个 APP 上下文和独立 PostgreSQL schema 验证隔离、相同 ID 的不同内容和各自有效期，直接测量 Redis 剩余 TTL，验证访问不续期。
- [x] 验证 Redis 客户端缺失或失效时拒绝签发及取流、查询串移除、仅凭登录身份不能取流、Auto 签发执行失败不回退。
- [x] 验证 Silo 和 OSS 的真实存储签名到期。
- [ ] 验证外部日志脱敏。

## 分片与续传

- [x] 迁移 t_file_upload，验证任务隔离、进度持久化、并发乱序、重复分片、重启续传和过期回收。
- [x] 验证驱动没有原生分片能力时也能续传，覆盖整文件校验失败和重复完成。
- [x] 验证大文件流式合并、整文件摘要和长度校验，以及中断、重试和清理期间的并发安全。

## 发布验收

- [ ] 运行[验收场景](requirements.md)，发布后补充 doc/modules/file/readme.md 与 skills/eta-file。
- [ ] 验证业务应用无需安装 Drive 即可上传、关联文件和申请下载，记录实际测试过的数据库、Redis 和存储环境。

## 后续阶段

- [ ] 待讨论孤立业务附件清理，包括上传成功但表单未提交、附件替换及解绑后的处理。暂不确定清理条件和时限。
- [ ] 明确跨业务引用跟踪、最后引用解除后的保留期与重试间隔。引用不明时禁止自动删除。
- [ ] 实现延迟清理，验证保留期内重新引用、并发绑定和删除失败重试。
- [ ] 评估 OSS、MinIO 直接上传及其服务端校验方案。
- [ ] 验证 HEAD、Range 和中断重试可在有效期内复用同一 Token，按[预览时序图](design.md#预览时序图)联调 kkFileView。
- [ ] 评估利用 EntityConfig 简化通用业务附件授权，以及挂载存储中已有对象的需求。

## 验证记录

### 2026-12-21 · 上传历史与统一上传接口

复用本地 PostgreSQL、Redis 和临时 Local 存储，执行 `go test ./pkg/module/file -race -count=2 -shuffle=on -timeout=180s`，两轮通过。详见[记录和接口测试](../../pkg/module/file/record_test.go)。

- 通过 http_tes 验证五个上传入口的匿名拒绝、普通上传、本人秒传、他人摘要未命中、分片进度、任务目标隔离和重复完成。File 仍无上传记录 CRUD 或公开签发接口。
- 验证相同内容只保存一份、两名上传者各自留存名称、混合批次拒绝、不同 APP 隔离。验证记录写入失败时元数据回滚，分片任务过期清理后仍可验证上传资格。
- 使用 Node 和模拟的 fetch 验证前端示例在普通上传、秒传和分片三种分支下调用正确接口。
- 先前关于仅注册 GET 和 HEAD 的测试记录描述早期版本，本次新增五个 POST 上传路由。Drive 的目录上传与 drive_id 绑定仍见 [Drive 任务](../drive/tasks.md)。

### 2026-12-21 · 分片与断点续传

复用本地 PostgreSQL 和 Redis，采用临时 Local 存储。执行 `go test ./pkg/module/file -race -count=2 -shuffle=on -timeout=180s`，两轮通过。详见[分片测试](../../pkg/module/file/multipart_test.go)。

- 按默认配置实际写入 62 MiB，先上传 8 片，切换默认存储后逆序补齐其余 5 片。校验原实例、合并文件长度和 SHA-256。
- 单独启动新的测试进程，重新建立上下文，从数据库恢复首片进度，补传并完成。另测创建者、目标和 APP 隔离，修改配置后仍按原分片计划恢复。
- 验证缺片、片号越界、长短错误、重复提交与冲突、并发完成、已有文件去重、篡改分片、整文件摘要不符和 MIME 策略变更。
- 在独立测试 schema 中模拟到期，用并发扫描验证写入中清理和过期拒绝。确认回收完成记录不删除物理文件。直接调用回收函数，未等待定时器的十分钟周期。
- 执行 `go test ./pkg/common/storage ./pkg/module/storage -count=1`，两包通过。使用 Node 执行 [JavaScript 示例](api.md#分片调用示例)，以缩小的 Blob 验证只补传第 9–13 片、最后一片长度和峰值并发 3。
- 尚未通过真实 OSS、MinIO、浏览器断网和多台 Eta 联调。超大量分片时的 JSON 更新与合并期间数据库连接占用仍需压测。

### 2026-12-21 · 故障补偿与 APP 隔离

使用已有本地 PostgreSQL 与 Redis，执行 `go test ./pkg/module/file -race -count=2 -shuffle=on`，两轮通过。未停止服务，未创建新的服务实例。

- [上传异常](../../pkg/module/file/failure_test.go)覆盖读流中断、请求中途取消、只读事务拒绝写入、事务实际提交后模拟丢失回包，以及回滚后模拟提交结果不明。确认成功的记录仍能读取原内容，结果不明时保留对象并返回可识别错误。另验证驱动签名失败时不回退、错误中不透出驱动详情。
- [APP 隔离](../../pkg/module/file/isolation_test.go)复用默认 APP，另建随机 PostgreSQL schema，用临时缓存提供第二个 APP 的元数据。验证同内容分别去重、相同 ID 不同内容、伪造请求头与文件参数无效。两个 APP 分别使用默认 300 秒与 setting 中的 45 秒，实测 Redis PTTL 随访问时间减少。测试结束清理本轮 schema 和缓存，不创建平台 APP 记录。
- [Redis 故障](../../pkg/module/file/access_test.go)使用空客户端和已关闭的独立客户端，验证签发不返回 URL，GET、HEAD 拒绝取流。尚未做真实集群断网或故障切换演练。

### 2026-12-21 · 业务入口授权边界

执行 `go test ./pkg/module/file -count=2 -shuffle=on`，两轮通过。TestFileMigration 验证 File 仅注册 GET 和 HEAD 取流。TestBusinessAccess 使用模拟的逻辑关联和两名用户上下文，真实执行 File 签发、Redis 授权和 HTTP 取流，覆盖非上传者访问及仅凭 ID 和登录态取流被拒。Drive 和合同的实际 HTTP 授权尚未实现，完整矩阵留在 [Drive 任务](../drive/tasks.md)。

### 2026-12-21 · File 服务端与 HTTP 取流

复用维护者已启动的 PostgreSQL 和 Redis，按 .local/config_local.yml 初始化 http_tes。测试通过内存默认配置使用临时私有目录，要求测试 APP 和平台没有覆盖该默认值的 Storage 配置。清理仅针对本轮随机实例编码的行、测试授权和临时文件。保留迁移后的表和索引。

| 命令 | 结果 |
| --- | --- |
| `go test ./pkg/module/file -count=2 -shuffle=on` | 两轮通过，包含重复迁移、路由边界、并发去重、大小与类型限制、授权复用和三种签发模式 |
| `go test ./pkg/module/file -race -count=1` | 通过，覆盖并发上传与并发读取 |
| `go test ./pkg/common/storage ./pkg/module/storage -count=1` | 两包通过，Local 的 Open 保留 Seek 能力 |

[测试代码](../../pkg/module/file/http_test.go)验证 5 个并发上传返回同一 ID 且仅保留一个对象。通过 Gin 测试临时授权、登录凭据无法替代授权、GET、HEAD、Local Range、1 秒到期和查询串移除。OSS 仅执行离线签名，未访问真实 Bucket。尚未验证真实双 APP、Redis 故障、数据库故障和第三方签名实际到期。未运行全仓测试。

### 2026-12-19 · Storage 基础层

环境为 macOS amd64、Go 1.27.4。使用临时目录、本机 HTTP 模拟服务、离线 OSS URL 签发和内存配置。

| 验证命令 | 结果 |
| --- | --- |
| `go test ./pkg/common/storage -run '^TestAppStorageFolder$' -count=1` | 移除旧测试的动态格式日志后通过 |
| `go test ./pkg/common/storage ./pkg/module/storage -count=2 -shuffle=on` | 两轮随机顺序通过 |
| `go test ./pkg/common/storage ./pkg/module/storage -race -count=1` | 最终两个包均通过，含并发注册 |
| `go test ./pkg/common/storage ./pkg/module/storage -count=1 -bench=BenchmarkStorageLocalStream -benchtime=3x -benchmem` | 测试通过。Local 写入 1 MiB 和 32 MiB 均为 34,464 B/op、35 allocs/op。仅衡量本次 Go 堆分配 |

覆盖旧路由注册、单实例配置、公共目录、管理员权限、Local 预签名与代理前缀、HEAD 和 Range、流中断和大小不匹配、路径边界、实例解析、S3 模拟读写与签名。非可回绕的 S3 输入使用临时磁盘，详见[实现范围](storage.md#实现范围)。

单独运行 setting 包时，既有 HTTP 测试初始化会加载本地配置并因服务配置检查失败而中断。新配置测试已放在 [Storage 调用方](../../pkg/module/storage/config_test.go) 隔离运行，移除了配置加载时打印完整内容的调试日志。未运行全仓集成测试，真实存储及数据库联调仍需独立环境。

### 2026-12-22 · Silo 与阿里云 OSS 实测

[可选联调测试](../../pkg/module/file/storage_live_test.go)使用现有 APP 测试库、Redis 和独立随机前缀 eta-live/。仅在明确启用时写入。每组环境变量以 MINIO_ 或 OSS_ 开头，包含 ENDPOINT、ACCESS_KEY、SECRET_KEY、BUCKET_NAME，可选 REGION。要求测试前缀支持上传、读取、查询元数据和删除。禁止提交 .env 或记录签名链接。

```sh
ETA_STORAGE_LIVE=yes uv run --no-project --no-cache --python "$(pyenv which python)" --no-python-downloads --env-file .local/.env go test ./pkg/module/file -run '^TestStorageLive$' -count=1
```

- Silo 通过上传、Stat、代理取流、Direct、Auto、删除与删除后不存在检查。
- OSS 首次上传返回 NotImplemented。针对 aliyun_oss 将 SDK 请求校验和设为仅在协议要求时发送后，上传、Stat、代理和两种直连均通过。删除返回 AccessDenied，测试未全通过。等待测试前缀的删除授权后先清理本次对象，再复验。未验证签名过期和分片。
- go test ./pkg/common/storage ./pkg/module/storage -count=1 两包通过。

### 2026-12-22 · 原生 SDK 复验

替换 AWS SDK 后，Silo 通过 minio-go 完成 File 上传、Stat、代理、签名直连、自动选址、删除及删除后检查。阿里云 OSS Go SDK V2 使用上一轮的测试对象验证 Stat、读取和预签名下载，删除仍返回 AccessDenied。未新增 OSS 对象，原生 SDK 对真实 OSS 的上传与清理仍需授权后复验。此前的 AWS 校验和兼容配置已随旧驱动移除。

### 2026-12-22 · File 接口文档验收

- [接口参考](../../doc/modules/file/api.md)按[模块文档规范](../../.agents/skills/eta-doc-writing/SKILL.md)覆盖五个上传操作及 GET、HEAD 代理取流。已同步 OpenAPI 3.0.3、模块索引、上传指南与 eta-file Skill。
- `go test ./pkg/module/file -run 'Test(FileMigration|DirectUploadHTTP|DirectMultipartHTTP|Content|AppIsolation|UnavailableRedis|UploadPermission|DriveUploadHTTP|ContractAttachmentAccess)$' -count=1` 通过。覆盖登录拒绝、任务隔离、分片合并、内容读取、业务授权和跨 APP 场景。
- `./openapi/build.sh` 与 `./openapi/build.sh --check` 通过。全量 36 项操作，File 专用接口的 12 个请求和响应示例通过 Schema 校验。curl 片段通过 bash -n，文档和临时安装的 Codex、Claude Code Skill 链接及锚点检查通过。
- 未对公网执行 curl。HEAD 范围请求、416 及所有存储故障的 HTTP 映射尚未逐项实测。

### 2026-12-22 · Drive 调用 File 的上传异常验证

- [异常测试](../../pkg/module/file/drive_isolation_test.go)覆盖跨 APP 分片任务隔离、上传记录写入失败后的回滚和重试、过期清理及 HTTP 请求体提前结束和取消。验证清理不会误删仍在使用的文件。见 [Drive 回归记录](../drive/tasks.md#验证记录)。
- `go test ./pkg/module/file -race -run 'TestDriveUploadInterruptedHTTP|TestDriveAppHTTP|TestMultipartLarge|TestMultipartIntegrity|TestExpiredUpload|TestMultipart$' -count=1` 通过，包含 62 MiB 分片上传。真实网络断开及提交结果未知后的核对仍待验证。
- 复查已有 OSS 测试对象，删除仍返回 AccessDenied。未新增对象，待测试前缀获得删除权限后复验原生 SDK 上传与清理。

### 2026-12-22 · OSS 凭据更新后复验

- 先核对上轮遗留对象的键、大小和测试内容标记，删除后确认对象不存在。未将凭据、签名 URL 或实际存储地址写入仓库。
- [真实存储测试](../../pkg/module/file/storage_live_test.go)使用本地环境变量，通过 minio-go 访问 Silo，通过阿里云 OSS Go SDK V2 访问 OSS。两端均通过 File 上传、Stat、代理读取、直连与自动模式下载、删除及删除后 Stat 返回文件不存在的验证。
- 对同一对象签发 3 秒有效的 URL，首次 GET 返回 200，等待 5 秒后用原地址再次 GET 返回 403。两端完成清理。这轮使用小文件，未验证云端大文件分片。

在已配置本地测试数据库、Redis 和专用存储的环境按需执行。测试会在 `eta-live/` 下创建随机对象并在结束时删除。

```bash
uv run --no-project --no-cache --python "$(pyenv which python)" --no-python-downloads --env-file .local/.env env ETA_STORAGE_LIVE=yes go test ./pkg/module/file -run '^TestStorageLive$' -count=1 -v
```

### 2026-12-22 · 配置切换和旧版 Storage 入口

- [配置集成测试](../../pkg/module/file/storage_config_test.go)复用本地 PostgreSQL、Redis、临时 APP schema 与独立 Local 目录。通过指定 APP 库的 Setting 服务创建、修改和删除配置，验证缓存刷新和默认值回退。两个 APP 使用同名实例时路径各自独立。默认实例切换后新上传使用新实例，旧文件通过代理从原实例读取。
- 通过 Gin 和 http_tes 调用旧版预签名、PUT、GET、HEAD、列表及删除接口。独立目录下同名键在旧入口初次访问返回 404，写入及删除旧目录的对象后，File 私有对象仍可按原内容读取。此结论依赖目录分离，不覆盖共用根目录、重叠前缀或外部网关。
- `go test ./pkg/module/file -race -run 'TestStorageConfigHTTP|TestDriveAppHTTP' -count=2` 连续两轮通过。
- 单独验证通用 HTTP 写入时发现 [Setting 注册](../../pkg/eta/datin/entity_config.go)使用 LocatedAll，[通用控制器](../../pkg/core/controller/controller.go)依次写 APP 库和平台库。删除 APP 配置后，另一测试进程仍从平台库读取了本次临时配置。已核实并清理测试记录。上面的服务层用例不覆盖通用接口的双写行为。维护者确认保留现有双写和回退逻辑。没有 APP 级覆盖时可能读到平台配置。部署时需逐个核对 APP 的实际存储目录或对象前缀，避免与其他 APP 及旧入口共用私有空间。
- 六包回归通过。执行 `go test -p 1 ./pkg/common/storage ./pkg/module/storage ./pkg/module/drive ./pkg/module/file ./pkg/module/setting ./pkg/module/authorize/auth -count=1`。
