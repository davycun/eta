# Eta 模块索引

[开发指南](../readme.md) · [通用接口](../api/readme.md) · [接口路径](../routes.md)

模块首页说明使用场景与调用方式。遇到标准实体操作时，结合模块字段和通用接口参考阅读。

编写或更新模块文档请遵循[模块文档规范](../../.agents/skills/eta-doc-writing/references/module-structure.md)。完整设计见 [customsql](customsql/design.md)，使用说明也可参考 File 的[分步指南](file/readme.md)、[接口参考](file/api.md)、[前端示例](file/examples.md)和 [Go 集成](file/development.md)。

| 模块 | 使用场景 | 专题 |
| --- | --- | --- |
| [登录与会话](login/readme.md) | 账号登录、续期、退出 | — |
| [图形验证码与短信登录](captcha/readme.md) | 图形码、短信码与手机号登录 | — |
| [第三方登录](third/readme.md) | 钉钉、微信、企业微信和浙政钉 | — |
| [应用与成员](app/readme.md) | 应用选择与成员关系 | — |
| [用户与个人中心](user/readme.md) | 通讯录、个人资料、切换部门与改密 | — |
| [部门与组织树](dept/readme.md) | 组织树、子部门和成员分配 | — |
| [角色与用户关系](role/readme.md) | 角色定义与用户分配 | — |
| [数据权限与资源授权](authorize/readme.md) | 数据规则、资源授权和当前身份 | — |
| [菜单、页面与功能点](menu/readme.md) | 动态导航、页面、按钮和接口关联 | — |
| [数据字典](dict/readme.md) | 下拉选项和层级数据 | [示例](dict/examples.md) · [实体字段](dict/entity.md) |
| [自定义 SQL](customsql/readme.md) | 只读报表、版本及导出 | [架构](customsql/design.md) · [数据模型](customsql/database.md) · [接口](customsql/api.md) · [示例](customsql/examples.md) · [集成](customsql/development.md) |
| [动态模板设计](template/readme.md) | 定义巡检表单、创建业务表 | [示例](template/examples.md) · [实体字段](template/entity.md) · [动态表调用](template/dynamic-api.md) |
| [动态数据与巡检记录](data/readme.md) | 写入、筛选、更正和统计巡检记录 | — |
| [应用设置](setting/readme.md) | 存储和更新应用配置 | — |
| [批量解析名称](namer/readme.md) | 批量将 ID 转为显示名称 | — |
| [组合事务](integration/readme.md) | 多实体请求与顺序执行 | — |
| [操作日志](optlog/readme.md) | 按请求或操作者查日志 | — |
| [任务记录与导入导出边界](task/readme.md) | 任务字段与尚未实现的默认处理器 | — |
| [Drive 目录与共享](drive/readme.md) | 个人与团队目录、搜索、移动、共享、上传续传、限时访问、复制和删除 | [示例](drive/examples.md) · [15 个接口与 curl 示例](drive/api.md) · [后端集成](drive/development.md) |
| [File 物理文件服务](file/readme.md) | 直接上传、分片上传、断点续传分步指南与附件读取 | [示例](file/examples.md) · [七个接口与 curl 示例](file/api.md) · [后端集成](file/development.md) |
| [文件与对象存储](storage/readme.md) | 预签名、上传、下载和对象列表 | — |
| [业务短信与发送记录](sms/readme.md) | 发送业务验证码与查询任务 | — |
| [变更订阅与推送记录](subscribe/readme.md) | 注册服务端回调和核对投递 | — |
| [WebSocket 消息（可选）](ws/readme.md) | 可选模块的连接与事件处理 | — |
| [外部接口转发](forward/readme.md) | 按供应商转发与解析上游响应 | — |
| [传输加密接口](security/readme.md) | 公钥接口与加密客户端边界 | — |
| [应用迁移与数据库归属](migration/readme.md) | 本地库、应用库和 ES 迁移范围 | — |
| [数据库到 Elasticsearch 的同步](reload/readme.md) | 从数据库同步至 ES | — |
| [缓存管理](cache/readme.md) | 游标扫描、读取与短期测试值 | — |
