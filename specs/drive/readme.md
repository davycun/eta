# 文件资源管理（Drive）

[需求总览](../readme.md) · [开发计划](../plan.md) · [开发任务](tasks.md)

Drive 管理个人文件、团队目录和内部共享，复用 Eta RBAC。通过 [File](../file/readme.md) 存取内容。其他业务可选择[引用 Drive 或直接引用 File](design.md#其他业务引用-drive-文件)，均通过自己的接口授权。

**阶段**　[Go 实现](../../pkg/module/drive)已开始，目录操作、三种视图、授权与撤权、权限校验、管理员审计与内部签发可见[验证记录](tasks.md#验证记录)。目录、授权、上传和受控访问 HTTP 已接入，见[前端指南](../../doc/modules/drive/examples.md)和 [Skill](../../skills/eta-drive/SKILL.md)。

| 文档 | 内容 |
| --- | --- |
| [需求](requirements.md) | 使用场景与验收 |
| [架构](design.md) | 职责与调用流程 |
| [数据模型](database.md) | 字段、索引与 EntityConfig |
| [权限设计](permissions.md) | 权限位、继承、操作校验和框架验证 |
| [File 接入](../file/api.md) | 上传返回值与两种 URL 签发方式 |
| [接口草案](api.md) | 调用契约及示例 |
| [开发任务](tasks.md) | 待确认项与验证计划 |
