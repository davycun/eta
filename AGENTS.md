# Eta 开发协作指南

Eta 是供其他 Go 项目引入的开源框架，使用 Gin、GORM 和 Cobra。Go 版本与依赖以 [go.mod](go.mod) 为准。默认用中文沟通和维护项目文档，代码标识符、包名与现有模块保持一致。

## 开始工作

1. 先看本次请求和 `git status --short`，保留已有改动，特别留意未跟踪的文档和本地配置。只处理任务相关文件。
2. 用户要求“继续开发”或“按计划执行”时，从[当前开发计划](specs/plan.md#当前接续点)进入对应模块的任务清单，核对实际代码和上次验证结果。用户指定了其他任务时直接按该任务开展。
3. 从[需求索引](specs/readme.md)按需读取模块需求、设计及验收场景。规格描述目标，源码和测试反映现状。发现不一致时查清原因，区分已确认的决策、草案和待讨论项。
4. 常规实现沿用附近代码的约定。遇到影响公开接口兼容性、数据归属、权限边界或不可逆迁移的未决选择，说明影响并与维护者确认。继续处理不依赖该决定的工作。

## 仓库导航

| 位置 | 主要职责 |
| --- | --- |
| [cmd/server](cmd/server) | 启动命令和生命周期。注册顺序见 [lifecycle_init.go](cmd/server/lifecycle_init.go) |
| [pkg/common](pkg/common) | 上下文、数据库适配、缓存、存储等通用能力。避免引入具体业务模块依赖 |
| [pkg/core](pkg/core) | 实体、DTO、控制器、服务工厂、SQL 构建及 Hook |
| [pkg/eta](pkg/eta) | 实体、配置、中间件、插件和迁移装配 |
| [pkg/module](pkg/module) | 业务实体、服务、回调及专用路由 |
| [demo](demo) | 独立示例项目。先查看目标示例的说明和测试命令 |

追踪请求时可先读[架构与请求链路](doc/architecture.md)。扩展模块可对照[扩展指南](doc/extension.md)和[字典模块](pkg/module/dict)。

## 新增或修改模块

### 实体、数据库与迁移

- 普通持久化实体嵌入 [entity.BaseEntity](pkg/core/entity/entity.go)，复用 ID、审计字段等公共能力。关联实体参考现有 BaseEdgeEntity。使用[表名常量](pkg/eta/constants/tablename.go)和项目的 TableName 映射，避免硬编码 schema。
- 在[实体注册处](pkg/eta/datin/entity_config.go)配置 [iface.EntityConfig](pkg/core/iface/config.go)。核对 Namespace、Name、EntityType、Located、Migrate、Order 和 BaseUrl。仅内部使用的实体按需设置 DisableApi，迁移与接口发布分别决定。
- 区分本地库与 APP 库。使用请求或任务对应的数据库和 APP 上下文，禁止跨 APP 复用未隔离的数据或缓存。需要跨方言支持时优先复用 [dorm](pkg/common/dorm)。
- 同一事务内的校验和写入沿用当前事务连接。变更索引、约束或数据结构时，验证已有数据兼容性、重复迁移和失败恢复。参考[迁移指南](doc/migration.md)。

### 接口与业务扩展

- 先查[路由注册器](pkg/core/controller/registry.go)和[通用参数约定](doc/api.md)。已有 query、create、update、update_by_filters 等能力时直接复用。保持现有路径、请求字段、响应结构和错误语义兼容。
- 在默认读写前后附加业务校验，优先用[服务回调](pkg/core/service/hook)。需要替换业务流程时参考 DefaultService 与 ServiceType。专用实体操作可用 controller.Publish，独立路由在模块 InitModule 注册，并检查[模块装配入口](pkg/module/init.go)。
- 同时检查单条、批量、条件更新和专用接口。避免某条路径跳过字段白名单、权限、事务或并发控制。外部副作用要考虑失败补偿和重复提交。

### 认证、授权与配置

- [Auth 中间件](pkg/eta/middleware/auth.go)建立身份及 APP 上下文。[authorize](pkg/module/authorize) 和 [AuthFilter](pkg/eta/plugin/plugin_auth/auth.go) 提供授权关系及数据过滤。新增专用接口时核实其实际执行路径，验证无权限、管理员和跨 APP 场景。
- 配置优先复用 [setting](pkg/module/setting/config.go)。检查[默认配置注册](pkg/eta/datin/setting.go)、APP 范围、旧配置解析、配置更新后的缓存失效。公共扩展点应允许依赖方在自己的项目中接入实现。
- 仓库、示例、日志和测试输出避免包含真实密码、密钥、登录凭据或完整签名 URL。使用占位符和本地配置，勿提交 `config_local.yml`。前端静态配置对访问者可见。

## 验证与交接

- Go 代码修改后，对涉及文件执行 `gofmt -w <文件路径>`，先测试变更包，再按影响范围验证调用方。并发逻辑可在环境支持时加 `-race`。修复问题时补充能复现原行为的回归测试。
- 部分集成测试通过[测试配置加载器](pkg/common/http_tes/config.go)访问数据库和 Redis。运行 `go test ./...` 前确认使用隔离的可写测试环境。缺少外部服务时先运行独立测试，记录未覆盖项。启动服务可能触发迁移，参见[本地运行说明](readme.md#快速开始)。
- 文档变更检查相对路径、章节锚点、示例和索引。提交前查看 `git diff --check`、`git diff` 与 `git status --short`，另行检查未跟踪文件。
- [specs/](specs/readme.md) 维护需求和技术设计。模块 tasks.md 记录任务完成情况、实际验证命令、结果及未覆盖项。开发计划记录跨模块阶段、下一步和阻塞项。推进计划后更新接续点，阶段变化时同步总览。只有完成对应验证后才勾选任务。
- 功能对外可用后，更新 [doc/](doc/guide.md) 使用指南和相关 [skills/](skills/README.md)，同步索引。交付说明应列出本次变更、验证结果和遗留风险。
