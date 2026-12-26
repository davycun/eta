# 模块正式文档

以 [customsql](../../../../doc/modules/customsql/readme.md) 为完整样板。pkg/module 下的 Go 目录按相对路径映射到 doc/modules，子包保留层级。跨模块公共能力归入对应公共指南，公共字段引用 [BaseEntity](../../../../doc/api/base-entity.md)。已有目录及历史设计逐步迁移，迁移时检查所有链接、生成器映射及对外名称。

| 模板 | 何时写 | 交付要求 |
| --- | --- | --- |
| [指南](../assets/module-template/readme.md) | 每个模块 | 适用边界、概念、前置条件、操作步骤、完成标志、权限限制、常见错误及导航 |
| [技术设计](../assets/module-template/design.md) | 独立逻辑、流程或架构 | 源码入口、选型、流程图、职责、扩展、隔离、失败恢复 |
| [数据库](../assets/module-template/database.md) | 实体、表或迁移 | 注册、ER 图、字典、约束、升级及清理 |
| [接口](../assets/module-template/api.md) | HTTP 入口 | 通用操作链接公共页。专用操作按 [A–J](api-template.md) 逐项列出，共享响应集中定义，逐操作保留全部十节与独立 curl。按[清单](api-checklist.md)验收 |
| [开发](../assets/module-template/development.md) | Go 集成或扩展 | 下游项目配置、调用、Go 示例、校验和支持边界 |
| [示例](../assets/module-template/examples.md) | 有可演示的使用场景 | 连贯的脱敏数据、环境、操作、实际参数传递、失败恢复和验证 |

设计阶段先写适用的技术页，替换模板占位。允许引用真实源码、结构体及内部函数，标明稳定公开能力和内部细节。复杂语法可拆专题。没有对应能力时不创建空页。多个需求修改同一模块时合并到现有页面，历史理由和验收过程留在需求记录。
