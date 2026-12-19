# Eta 开发计划

[协作指南](../AGENTS.md) · [需求总览](readme.md) · [File 任务](file/tasks.md) · [Drive 任务](drive/tasks.md)

## 当前接续点

**2026-12-19 · 阶段 1 已完成本地实现与隔离验证，外部联调待补**

[Storage 基础层](file/tasks.md#存储基础层)已实现。两个 Storage 包的回归和竞态测试通过，见[验证记录](file/tasks.md#验证记录)。真实 MinIO、OSS、数据库配置刷新和完整 HTTP 链路尚未联调。

**测试环境验证**　按 [README](../readme.md#快速开始) 的模板，在独立端口使用 PostgreSQL 18 与 Redis 8 运行编译后的 Eta 和测试二进制。服务与进程内依赖健康检查均通过，`http_tes` 新用例连续两轮通过。重新测试时使用独立的 `.local/config_local.yml`。

**已修复的回归**　[Setting 实体](../pkg/module/setting/entity.go) 使用 GORM 创建时写入标签保护 namespace、category、name。2026-12-19 使用现有 `.local/config_local.yml` 和维护者启动的 PostgreSQL、Redis，执行 `go test ./pkg/module/setting -run '^TestCRUD$' -count=2`。按 ID 和按条件更新分别覆盖传入与省略 columns 的情况，[四个子用例](../pkg/module/setting/http_test.go) 均连续两轮通过，验证了定位字段保持不变、content 正常修改和测试数据清理。后续集成测试默认复用本地服务。

下一项是[阶段 2 的 File 数据模型](file/database.md)。对照 [EntityConfig](../pkg/eta/datin/entity_config.go) 及现有表名约定，确定 t_file 字段、联合唯一索引与内部 API 限制，先补迁移和隔离测试。上传调用 [ResolveStorage](../pkg/module/setting/config_storage.go) 固定实际实例编码。t_file_upload 的分片细节在阶段 3 验证。File、Drive 尚未发布。

## 设计完成情况

“已确认”指设计方向已定。实现状态以各模块任务清单和验证记录为准。

| 主题 | 状态 | 依据及待定细节 |
| --- | --- | --- |
| Storage、File、Drive 分层 | 已确认 | [File 架构](file/design.md)与 [Drive 架构](drive/design.md)。普通业务可直接引用 t_file |
| 驱动、流式读写及多实例 | 已确认 | [存储设计](file/storage.md)。兼容旧配置，支持第三方注册，S3 已支持指定环境变量名 |
| 普通上传、秒传、分片和续传 | 已确认 | [上传设计](file/upload.md)。阈值边界、计量单位及任务到期起算点待定 |
| 表级去重与业务附件授权 | 已确认 | [去重](file/design.md#文件去重与秒传)和[业务授权](file/design.md#业务授权)。绑定上传结果时如何证明使用资格待定 |
| 访问地址与有效期 | 已确认 | [签发模式](file/design.md#签发模式)为 Auto、Proxy、Direct。File Token 默认 5 分钟，可配置、可复用。直连时效及签名执行失败策略待定 |
| Drive RBAC 与目录继承 | 已确认 | [权限设计](drive/permissions.md)。源目录移出权限、同名处理和更新白名单待定 |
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

## 接续规则

每次推进后替换顶部接续点，写明日期、所处阶段、最后验证结果、未解决事项及下一项任务链接。细节和测试证据留在模块任务清单。若计划与代码进度不一致，先核实工作区及验证记录，再修正状态。阶段切换时同步[需求总览](readme.md)和模块入口。
