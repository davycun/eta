# 通用文件服务（File）

[需求总览](../readme.md) · [开发计划](../plan.md) · [开发任务](tasks.md)

File 负责文件上传、去重、存储与访问 URL 签发。Drive、合同和用户模块各自授权，可独立使用 File。

**阶段**　Storage 基础层已实现并通过[本地验证](tasks.md#验证记录)，真实存储联调待补。阶段 3 已实现 [File 服务端](../../pkg/module/file) 的普通上传、授权复用、[分片与续传](upload.md)、过期回收、签发及 HTTP 取流。[HTTP 上传](api.md#file-上传接口)由 File 统一提供，Drive 可复用 Go 函数提供目录上传。业务模块负责附件绑定验证和访问申请，参见[授权边界](design.md#业务授权)。发布后补齐 `doc/modules/file/readme.md` 和 `skills/eta-file`。

| 文档 | 内容 |
| --- | --- |
| [需求](requirements.md) | 使用场景与验收 |
| [架构](design.md) | 职责与调用流程 |
| [数据模型](database.md) | 字段、索引与 EntityConfig |
| [存储设计](storage.md) | 注册驱动、setting 多实例、旧配置兼容 |
| [上传设计](upload.md) | 普通上传、秒传、分片和断点续传 |
| [访问授权](design.md#文件下载与预览授权) | [Auto、Proxy、Direct](design.md#签发模式) 三种模式，Redis 临时 Token（默认 5 分钟内可重复使用） 和第三方预签名 URL |
| [接口草案](api.md) | 调用契约及示例 |
| [开发任务](tasks.md) | 待确认项与验证计划 |
