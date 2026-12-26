# Eta 需求总览

[独立需求与分支接续](changes/readme.md) · [项目路线图](plan.md) · [开发协作指南](../AGENTS.md)

新需求在 [changes](changes/readme.md) 跟踪，当前实现见[模块索引](../doc/modules/readme.md)。下表保留历史记录，随模块维护逐步迁移有效设计。

## 模块索引与开发进度

| 模块 | 主要需求 | 设计状态 | 开发进度 |
| --- | --- | --- | --- |
| [通用文件服务（File）](file/readme.md) | 存储驱动、上传与续传、去重、两种访问 URL | [业务授权与签发边界已确认](file/design.md) | [统一上传、断点续传与上传记录验证通过](file/tasks.md#验证记录) |
| [文件资源管理（Drive）](drive/readme.md) | 目录、个人与团队文件、共享、权限继承 | [依赖 File](drive/design.md) | [目录、授权、上传、受控访问、复制和删除已接入](drive/tasks.md) |

详见[开发顺序与阶段验收](plan.md#开发顺序与阶段验收)。合同等业务可[选择依赖 Drive 或 File](file/design.md#业务授权)，由业务自己的预览、下载接口独立授权。

## 框架能力规划

[运行时 API 发现与文档生成](api-discovery/readme.md)处于需求讨论阶段。[静态接口契约](../openapi/readme.md)已覆盖字典和动态数据的十项通用操作。

## 维护约定

- 每个模块的 `readme.md` 负责导航和阶段说明。先读 `requirements.md` 了解用户场景和验收标准，再读 `design.md` 了解技术方案。
- 根据复杂度增设数据库、权限、存储和 API 等专项设计。每项规则在一处维护完整定义，其他文档链接引用。
- 每个独立需求在 `specs/changes/<编号>/` 维护状态、负责人、分支、下一步和验证结果。同一人可并行负责多个需求。模块 tasks.md 保留模块级验收和里程碑。
- `specs/` 供开发者和编程工具规划实现。功能发布后，在 [doc/](../doc/readme.md) 提供使用文档，在 [skills/](../skills/readme.md) 提供 AI 调用指南。
