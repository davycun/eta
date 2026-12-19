# 文件资源管理（Drive）

[需求总览](../readme.md) · [开发计划](../plan.md) · [开发任务](tasks.md)

Drive 管理个人文件、团队目录和内部共享，复用 Eta RBAC。通过 [File](../file/readme.md) 存取内容。其他业务无需依赖 Drive。

**阶段**　架构已确认，接口为设计草案，尚未编码。计划包名 `pkg/module/drive`，路由前缀 `/drive`。发布后补齐 `doc/drive.md` 和 `skills/eta-drive`。

| 文档 | 内容 |
| --- | --- |
| [需求](requirements.md) | 使用场景与验收 |
| [架构](design.md) | 职责与调用流程 |
| [数据模型](database.md) | 字段、索引与 EntityConfig |
| [权限设计](permissions.md) | 权限位、继承、操作校验和框架验证 |
| [File 接入](../file/api.md) | 上传返回值与两种 URL 签发方式 |
| [接口草案](api.md) | 调用契约及示例 |
| [开发任务](tasks.md) | 待确认项与验证计划 |
