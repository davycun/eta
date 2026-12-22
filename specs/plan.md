# Eta 开发计划

[协作指南](../AGENTS.md) · [需求总览](readme.md) · [File 任务](file/tasks.md) · [Drive 任务](drive/tasks.md)

## 当前接续点

**2026-12-22 · Template 编码和物理表名解析**

- [解析规则](../doc/modules/template/api.md#编码解析规则)已确认并实现。当前 APP 内优先精确匹配 code，无同名编码再按实际物理表名查找。命中禁用模板返回错误。回退时多个模板共用表名则拒绝歧义请求。权限插件只移除一层完整的 d_ 前缀。
- [解析单测](../pkg/module/template/cache_test.go)、[表名比较单测](../pkg/eta/plugin/plugin_auth/auth_test.go)和[路由集成测试](../pkg/module/template/data/documented_test.go)连续两轮通过。已复现旧解析串表，验证修复后五个相似编码在普通 HTTP 请求及组合事务中的数据相互独立。自定义表名、禁用和重复表名通过单元测试验证。
- eta-template 和 eta-data 已同步。10 项 Node 测试、OpenAPI 构建与 --check、临时安装后链接及锚点检查通过。旧服务升级前核对以表名访问的客户端和权限配置。此次不迁移历史数据，不调整 Hook 注册约定。

**2026-12-22 · Template 文档和动态表回归**

已按 File 样板整理[巡检建表指南](../doc/modules/template/readme.md)、[接口参考](../doc/modules/template/api.md)、[前端示例](../doc/modules/template/examples.md)、[Go 接入](../doc/modules/template/development.md)及两份专题。同步 eta-template、eta-data 和 OpenAPI。编码和物理表名兼容规则见上方验收记录。

- [HTTP 测试](../pkg/module/template/data/documented_test.go)在本地 PostgreSQL、Redis 复现动态表 update_by_filters 返回 500。通用服务改用请求中解析出的表名。验证建表、回查、无登录拒绝及动态表十项操作，条件更新只影响目标行。测试清理随机表及定义。
- `go test -p 1 ./pkg/module/template ./pkg/module/template/data ./pkg/module/dict ./pkg/module/setting -run '^(TestTable|TestDocumentedTemplate|TestDocumentedAPI|TestCRUD)$' -count=2` 两轮通过。Go 示例独立编译通过。
- `./openapi/build.sh` 和 `./openapi/build.sh --check` 通过，52 项操作。校验 20 个模板及动态数据请求示例、curl 语法和临时安装到 Codex、Claude Code 后的相对链接与锚点。`node --test skills/tests/*.test.mjs` 九项通过，含模拟请求执行文档示例。
- 未做真实浏览器端到端、跨 APP 角色矩阵、模板结构迁移与删除测试。默认菜单鉴权忽略列表含 /template/.*，部署时核对管理接口授权。

**2026-12-22 · 存储联调与 APP 配置隔离**

[Storage 基础层](file/tasks.md#存储基础层)已实现。两个 Storage 包的回归和竞态测试通过，见[验证记录](file/tasks.md#验证记录)。2026-12-22 已切换 MinIO 和 OSS 原生 SDK。Silo 和 OSS 均通过原生 SDK 上传、代理下载、签名直连、到期拒绝及清理验证。上轮 OSS 遗留对象已删除。

**测试环境验证**　按 [README](../readme.md#快速开始) 的模板，在独立端口使用 PostgreSQL 18 与 Redis 8 运行编译后的 Eta 和测试二进制。服务与进程内依赖健康检查均通过，`http_tes` 新用例连续两轮通过。重新测试时使用独立的 `.local/config_local.yml`。

**已修复的回归**　[Setting 实体](../pkg/module/setting/entity.go) 使用 GORM 创建时写入标签保护 namespace、category、name。2026-12-19 使用现有 `.local/config_local.yml` 和维护者启动的 PostgreSQL、Redis，执行 `go test ./pkg/module/setting -run '^TestCRUD$' -count=2`。按 ID 和按条件更新分别覆盖传入与省略 columns 的情况，[四个子用例](../pkg/module/setting/http_test.go) 均连续两轮通过，验证了定位字段保持不变、content 正常修改和测试数据清理。后续集成测试默认复用本地服务。

阶段 2 已接入 [File 服务端](file/api.md) 与临时 URL 取流。见[测试记录](file/tasks.md#验证记录)。已确认[各业务入口独立授权](file/design.md#业务授权)，附件绑定由业务校验。[故障补偿与隔离测试](file/tasks.md#验证记录)连续两轮通过竞态检查。

阶段 3 已实现 [t_file_upload 与续传](file/upload.md)，默认 50 MiB 以内普通上传，超过时每片 5 MiB、前端并发 3。新分片确认后有效期重置为 24 小时。已验证新进程恢复、62 MiB 实传、并发完成和过期回收，详见[验证记录](file/tasks.md#验证记录)。业务 HTTP 断开、存储外部联调及保留对象的后续核对仍列在 [File 任务](file/tasks.md#file-基础能力)。

[File 上传接口](file/api.md#file-上传接口)已接入。上传成功后写入 [t_file_upload_record](file/database.md#上传记录)，新增附件由业务方调用 CheckUploadPermission。各业务仍独立提供预览及下载接口。Drive 已提供同类上传入口，复用 File 函数并返回 drive_id。

当前处于[阶段 4 Drive](drive/tasks.md#文件与目录管理)。已实现目录写入、授权继承、附件选择校验与内部签发的 Go 函数。已完成[三种视图与目录查询](drive/api.md#服务端目录查询)、授权后分页及现有 Drive 操作的管理员审计。已接入[直接授权、撤权及审计](drive/permissions.md#授权维护)，通用授权写入已增加保护。已接入[目录和授权 HTTP 接口](../doc/modules/drive/examples.md)，[Drive 上传和受控访问](../doc/modules/drive/api.md)已接入，分片和 File 直传任务隔离。复制、删除及[模拟合同跨入口验收](drive/permissions.md#跨入口验收)已完成。已补充[跨 APP 上传、访问和失败审计验证](drive/tasks.md#验证记录)。[APP 库配置切换与旧入口隔离](file/tasks.md#验证记录)通过。通用 /setting 双写后发现平台库残留临时配置，已清理。维护者确认保留 /setting 双写与平台默认值回退。部署时应核对各 APP 的实际存储空间。前端演示暂缓。File、Drive 尚未发布。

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

## 接续规则

每次推进后替换顶部接续点，写明日期、所处阶段、最后验证结果、未解决事项及下一项任务链接。细节和测试证据留在模块任务清单。若计划与代码进度不一致，先核实工作区及验证记录，再修正状态。阶段切换时同步[需求总览](readme.md)和模块入口。
