---
name: eta-doc-writing
description: 从设计到交付维护 Eta 的技术设计、数据库模型、模块指南、API 参考、浏览器示例和 Go 集成文档。区分通用实体、动态表与专用接口。
---

# 维护 Eta 模块设计和使用文档

计划确认后先读[六类页面分工](references/module-structure.md)，对照 [customsql](../../../doc/modules/customsql/readme.md) 和实际源码。设计、实现、验收在同一工作树迭代同一组页面。未实现或未验证的行为明确标注，合并前按测试证据校正。局部修改只更新受影响页面。

| 当前任务 | 读取内容 |
| --- | --- |
| 查接口来源、通用操作、实体字段和权限 | [接口分类和源码追踪](references/common-api.md) |
| 按 File 写整页导航、公共模型、逐操作 A–J 和验证依据 | [A–J 模板](references/api-template.md) |
| 接线、登录、交互与失败恢复 | [前端示例](references/frontend-examples.md) |
| 下游 Go 代码、调用链与扩展点 | [开发指南](references/development-guide.md) |
| 链接、示例、导航及契约交付 | [验收](references/validation.md) |

从本需求提炼已确认的长期行为写入模块文档，临时状态与交接留在独立需求目录。以下游用户实际能执行的路径为准。通用接口逐项链接公共操作页，专用处理器独立描述。区分已验证、实现待验证、预留和废弃。契约或生成源变化时用 [eta-openapi](../eta-openapi/SKILL.md)。
