# Eta 历史里程碑与验证记录

[项目路线图](plan.md) · [独立需求](changes/readme.md)

以下为切换到独立需求管理前的记录，保留当时的实施和验证范围。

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
