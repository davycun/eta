# Eta 开发计划

[协作指南](../AGENTS.md) · [需求总览](readme.md) · [File 任务](file/tasks.md) · [Drive 任务](drive/tasks.md)

## 项目路线图

本页维护项目阶段、长期方向和跨需求依赖。各分支通过[独立需求入口](changes/readme.md)恢复工作。切换前的[历史里程碑与验收记录](milestones.md)保留备查。

- File 和 Drive 已接入存储、上传、授权和受控访问，尚未发布。后续按阶段验收，前端演示暂缓。
- Template 已覆盖建表、动态操作与编码解析。权限、结构变更及其他模块文档按具体需求推进。
- 不同需求可独立推进。共享接口、数据库结构或生成产物时，先在各自需求中记录依赖和合并顺序。

## 文档建设进度

第一批已建立[通用操作和 Filters](../doc/api/readme.md)、[模块样板](../doc/readme.md#通用-api-与模块参考)及 [uv 构建工具](../openapi/readme.md)。下一批逐模块核实字段可写性、专用路由和权限差异，扩充 OpenAPI 覆盖。运行时元数据发现单独按[需求](api-discovery/readme.md)讨论。

## 设计完成情况

“已确认”指设计方向已定。实现状态以各模块任务清单和验证记录为准。

| 主题 | 状态 | 依据及待定细节 |
| --- | --- | --- |
| Storage、File、Drive 分层 | 已确认 | [File 架构](file/design.md)与 [Drive 架构](drive/design.md)。普通业务可直接引用 t_file |
| 驱动、流式读写及多实例 | 已确认 | [存储设计](file/storage.md)。兼容旧配置，支持第三方注册，S3 已支持指定环境变量名 |
| 普通上传、秒传、分片和续传 | 已确认 | [上传设计](file/upload.md)。普通上传默认 50 MiB 含边界，分片从最后一次成功确认新分片起算 |
| 表级去重与业务附件授权 | 已确认 | [去重](file/design.md#文件去重与秒传)和[业务授权](file/design.md#业务授权)。业务按依赖保存 drive_id 或 file_id，调用相应内部函数，权限不随引用继承 |
| 访问地址与有效期 | 已确认 | [签发模式](file/design.md#签发模式)为 Auto、Proxy、Direct。File Token 默认 5 分钟，可配置、可复用。直连暂用独立 300 秒配置，签名失败返回错误 |
| Drive RBAC 与目录继承 | 已确认 | [权限设计](drive/permissions.md)。同名自动编号，移动要求源目录 Edit，更新仅允许 name、parent_id、inherit_auth 并逐项鉴权 |
| 数据库字段、约束和 API | 草案 | [File 数据库](file/database.md)、[File 接口](file/api.md)、[Drive 数据库](drive/database.md)、[Drive 接口](drive/api.md)，在相应阶段定稿 |
| 孤立附件清理与预览 | 后续讨论 | [File 后续阶段](file/tasks.md#后续阶段)。跨业务引用不明时保留物理文件，kkFileView 后续联调 |

## 开发顺序与阶段验收

| 阶段 | 任务入口 | 完成依据 |
| --- | --- | --- |
| 1 · Storage 基础设施 | [存储基础层](file/tasks.md#存储基础层) | 旧接口与旧配置回归通过。Local、S3、第三方注册和多实例切换有测试，记录 MinIO、OSS 的实际验证范围 |
| 2 · File 基础服务 | [File 基础能力](file/tasks.md#file-基础能力) | 实体迁移可重复执行。普通上传、去重、秒传和授权下载可用，三种签发模式及 APP 隔离通过验证 |
| 3 · File 高级能力 | [分片与续传](file/tasks.md#分片与续传) | 验证断网与重启续传、乱序并发、重复完成、整文件校验、大文件流式处理及过期任务回收 |
| 4 · Drive 文件资源管理 | [Drive 任务](drive/tasks.md#文件与目录管理) | 完成目录与文件操作、三种用户视图及权限继承。验证通用接口、批量操作及两种访问地址的授权边界 |
| 5 · 集成验证与交付 | [File 验收](file/tasks.md#发布验收)与 [Drive 验收](drive/tasks.md#发布验收) | 执行跨模块测试，完善 doc、skills 和索引。通过前端 Demo 验证上传、目录授权和下载，并记录未覆盖环境 |

阶段 3 的临时分片回收与长期无人引用的业务附件清理分开处理。后者及存储直传、kkFileView 预览不作为本轮交付条件。
