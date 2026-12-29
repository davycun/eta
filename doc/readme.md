# Eta 开发指南

- [自定义 SQL 查询与报表](modules/customsql/readme.md)（PostgreSQL，支持原生和 WASM 解析）

[项目首页](../readme.md) · [AI 技能安装指南](../skills/readme.md) · [本地运行](../readme.md#快速开始) · [前端接入](client.md) · [接口路径索引](routes.md) · [架构与源码](architecture.md)

Eta 是基于 Gin 与 GORM 的 Go Web 应用框架。它把用户、应用和权限管理与通用的数据读写流程放在同一服务中。固定业务可以注册 Go 实体，字段经常变化的表单可以用模板定义。两者共用分页、过滤、统计和修改参数。

## 通用 API 与模块参考

[通用接口总览](api/readme.md) · [Filters](api/filters/readme.md) · [实体公共字段](api/base-entity.md) · [OpenAPI](../openapi/readme.md) · [AI 开发入口](ai/readme.md)

普通实体可参考[字典模块](modules/dict/readme.md)查看字段和开放操作，使用[模板与动态表接口](modules/template/api.md)时换成实际 code。专用契约见 [Drive](modules/drive/api.md) 和 [File](modules/file/api.md)。编写模块文档统一遵循[模块文档规范](../.agents/skills/eta-doc-writing/references/module-structure.md)，以 [File](modules/file/readme.md) 为样板。

## 从一个任务开始

- **第一次连接后端**　复制[请求函数](client.md)，用[测试账号登录](modules/login/readme.md)，再[查询内置字典](modules/dict/examples.md)。这条路径不需要新建业务表。
- **做一个巡检页面**　准备[结果选项](modules/dict/examples.md)，创建[巡检模板](modules/template/readme.md)，再[提交记录并筛选异常](modules/data/readme.md)。最后用[统计查询](stats.md)给页面增加汇总。
- **让新同事看到页面**　确认[应用成员](modules/app/readme.md)，设置[所属部门](modules/dept/readme.md)，分配[角色](modules/role/readme.md)，建立[菜单](modules/menu/readme.md)与[授权关系](modules/authorize/readme.md)，再用该用户验证导航。
- **增加独立后端模块**　先读[架构](architecture.md)，再按[扩展步骤](extension.md)注册实体和业务回调，最后[迁移目标应用](modules/migration/readme.md)。

## 先分清三种名称

| 业务 | HTTP 前缀 | 注册名或模板编码 | 数据库表名 |
| --- | --- | --- | --- |
| 字典 | /dict | eta_dict | t_dictionary |
| 部门 | /department | eta_department | t_department |
| 巡检模板生成的业务数据 | /data/inspection | inspection | d_inspection（默认） |

前端发请求时使用 HTTP 前缀。组合事务的 entity_code 使用注册名或模板编码，变更订阅的 target 使用表名。具体配置见[实体清单](../pkg/eta/datin/entity_config.go)和[表名常量](../pkg/eta/constants/tablename.go)。

## 文档目录

可从[模块索引](modules/readme.md)按模块名查找首页、字段和示例。

每章示例复用[前端接入](client.md)中的 api 函数。示例中的业务 ID、域名、文件、表单变量由调用方提供。涉及建表、修改、发送或同步的操作请使用独立测试环境。

### 基础与接入

| 文档 | 适用场景 |
| --- | --- |
| [前端接入与错误处理](client.md) | Fetch 封装、登录后首个查询、响应与错误处理 |
| [实体增删改查与统计](api.md) | 分页、条件、详情、批量修改与删除 |
| [统计、分组与窗口查询](stats.md) | 计数、分组、HAVING 与窗口计算 |
| [架构、启动与请求链路](architecture.md) | 启动阶段、中间件、服务工厂与调用时序 |
| [新增实体、服务和回调](extension.md) | 增加设备实体、专用路由和回调 |

### 身份、组织与权限

| 文档 | 适用场景 |
| --- | --- |
| [登录与会话](modules/login/readme.md) | 账号登录、续期、退出 |
| [图形验证码与短信登录](modules/captcha/readme.md) | 图形码、短信码与手机号登录 |
| [第三方登录](modules/third/readme.md) | 钉钉、微信、企业微信和浙政钉 |
| [应用与成员](modules/app/readme.md) | 应用选择与成员关系 |
| [用户与个人中心](modules/user/readme.md) | 通讯录、个人资料、切换部门与改密 |
| [部门与组织树](modules/dept/readme.md) | 组织树、子部门和成员分配 |
| [角色与用户关系](modules/role/readme.md) | 角色定义与用户分配 |
| [数据权限与资源授权](modules/authorize/readme.md) | 数据规则、资源授权和当前身份 |
| [菜单、页面与功能点](modules/menu/readme.md) | 动态导航、页面、按钮和接口关联 |

### 业务数据

| 文档 | 适用场景 |
| --- | --- |
| [数据字典](modules/dict/readme.md) | 下拉选项和层级数据 |
| [动态模板设计](modules/template/readme.md) | [建表与数据接口](modules/template/api.md) · [前端 CRUD](modules/template/examples.md) · [Go 接入](modules/template/development.md) |
| [动态数据与巡检记录](modules/data/readme.md) | 写入、筛选、更正和统计巡检记录 |
| [应用设置](modules/setting/readme.md) | 存储和更新应用配置 |
| [批量解析名称](modules/namer/readme.md) | 批量将 ID 转为显示名称 |
| [组合事务](modules/integration/readme.md) | 多实体请求与顺序执行 |
| [操作日志](modules/optlog/readme.md) | 按请求或操作者查日志 |
| [任务记录与导入导出边界](modules/task/readme.md) | 异步导入、进度及失败行 |

### 文件、消息和集成

| 文档 | 适用场景 |
| --- | --- |
| [Drive 目录与共享](modules/drive/readme.md) | 从个人目录到附件绑定 · [15 项专用接口](modules/drive/api.md) |
| [File 物理文件服务](modules/file/readme.md) | 直接上传、分片续传与[七个专用接口](modules/file/api.md) |
| [文件与对象存储](modules/storage/readme.md) | 预签名、上传、下载和对象列表 |
| [业务短信与发送记录](modules/sms/readme.md) | 发送业务验证码与查询任务 |
| [变更订阅与推送记录](modules/subscribe/readme.md) | 注册服务端回调和核对投递 |
| [WebSocket 消息（可选）](modules/ws/readme.md) | 可选模块的连接与事件处理 |
| [外部接口转发](modules/forward/readme.md) | 按供应商转发与解析上游响应 |
| [传输加密接口](modules/security/readme.md) | 公钥接口与加密客户端边界 |

### 部署与运维

| 文档 | 适用场景 |
| --- | --- |
| [应用迁移与数据库归属](modules/migration/readme.md) | 本地库、应用库和 ES 迁移范围 |
| [数据库到 Elasticsearch 的同步](modules/reload/readme.md) | 从数据库同步至 ES |
| [缓存管理](modules/cache/readme.md) | 游标扫描、读取与短期测试值 |

## 当前实现边界

- 默认支持[异步导入](api/import.md)，支持[异步导出](api/export.md)。导入进度和失败行查询详见[任务说明](modules/task/readme.md)。
- WebSocket 模块未加入默认启动清单。短信、存储、外部登录、转发和 Elasticsearch 需要对应的应用或环境配置。
- 接口示例依据当前仓库代码编写。自定义模块可以改变字段、权限和响应处理，联调时请确认部署版本。
