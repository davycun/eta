---
name: eta-doc-writing
description: 编写或修订 Eta 的 doc 模块指南、API 参考、浏览器示例和 Go 集成文档。区分通用实体、动态表与专用接口。
---

# 维护 Eta 使用文档

以 [File](../../../doc/modules/file/readme.md) 为样板，帮助开发者和 AI 无需阅读源码即可正确调用。先确定是新增、整体重写还是局部修订。

- 整体编写时先看[四页分工](references/module-structure.md)，对照 File 四页，用同一组脱敏数据串起步骤、请求、响应和验证。按需取用[指南模板](assets/module-template/readme.md)、[接口模板](assets/module-template/api.md)、[前端模板](assets/module-template/examples.md)或[后端模板](assets/module-template/development.md)，替换所有占位并删除不适用的部分。
- 局部修改只看相关专题、目标页面和对应 File 样例，保留已有专题与有效链接。不要为填满模板编造能力。

| 当前任务 | 读取内容 |
| --- | --- |
| 查接口来源、通用操作、实体字段和权限 | [接口分类和源码追踪](references/common-api.md) |
| 编写专用操作的参数、响应、错误和 curl | [A–J 模板](references/api-template.md) |
| 接线、登录、交互与失败恢复 | [前端示例](references/frontend-examples.md) |
| 下游 Go 代码、调用链与扩展点 | [开发指南](references/development-guide.md) |
| 链接、示例、导航及契约交付 | [验收](references/validation.md) |

从本需求提炼已确认的长期行为写入模块文档，临时状态与交接留在独立需求目录。以下游用户实际能执行的路径为准。通用接口逐项链接公共操作页，专用处理器独立描述。区分已验证、实现待验证、预留和废弃。契约或生成源变化时用 [eta-openapi](../eta-openapi/SKILL.md)。
