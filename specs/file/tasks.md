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

- [ ] 使用隔离环境验证真实 MinIO 和 OSS 的上传、下载、签名、删除及服务端错误映射。
- [ ] 在独立测试 APP 中验证 setting 更新与缓存失效、跨 APP 配置隔离及原 HTTP 路由端到端行为。

## File 基础能力

- [ ] 按[数据库设计](database.md)实现实体、EntityConfig、迁移及联合唯一索引，确认 t_file 无通用 API。
- [ ] 定稿上传结果的绑定验证、上传限制、阈值单位及到期起点。
- [ ] 实现[上传和秒传](design.md#文件去重与秒传)，测试并发上传、重复内容、取消与事务失败补偿。
- [ ] 按[上传设计](upload.md)接入 setting 限制和默认参数，覆盖阈值边界、超限、类型检查及配置变更。
- [ ] 确认签发函数签名、路由、直连时效及 Auto 遇到签名执行错误时的处理。
- [ ] 实现[三种签发模式](design.md#签发模式)，覆盖默认 Auto、强制 Proxy、Direct 不可用时返回错误及不同驱动和配置组合。
- [ ] 实现[受控下载](design.md#文件下载与预览授权)，验证默认 300 秒、APP 自定义有效期、并发复用、访问不续期、到期拒绝、跨文件及跨 APP 隔离。
- [ ] 验证 Redis 故障拒绝、日志脱敏、仅凭登录身份不能取流、旧存储入口隔离及签名到期。

## 分片与续传

- [ ] 迁移 t_file_upload，验证任务隔离、进度持久化、并发乱序、重复分片、重启续传和过期回收。
- [ ] 验证驱动没有原生分片能力时也能续传，覆盖整文件校验失败和重复完成。
- [ ] 验证大文件流式合并、整文件摘要和长度校验，以及中断、重试和清理期间的并发安全。

## 发布验收

- [ ] 运行[验收场景](requirements.md)，发布后补充 doc/file.md 与 skills/eta-file。
- [ ] 验证业务应用无需安装 Drive 即可上传、关联文件和申请下载，记录实际测试过的数据库、Redis 和存储环境。

## 后续阶段

- [ ] 待讨论孤立业务附件清理，包括上传成功但表单未提交、附件替换及解绑后的处理。暂不确定清理条件和时限。
- [ ] 明确跨业务引用跟踪、最后引用解除后的保留期与重试间隔。引用不明时禁止自动删除。
- [ ] 实现延迟清理，验证保留期内重新引用、并发绑定和删除失败重试。
- [ ] 评估 OSS、MinIO 直接上传及其服务端校验方案。
- [ ] 验证 HEAD、Range 和中断重试可在有效期内复用同一 Token，按[预览时序图](design.md#预览时序图)联调 kkFileView。
- [ ] 评估利用 EntityConfig 简化通用业务附件授权，以及挂载存储中已有对象的需求。

## 验证记录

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
