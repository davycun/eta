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
- 同一事务内的校验和写入沿用当前事务连接。变更索引、约束或数据结构时，验证已有数据兼容性、重复迁移和失败恢复。参考[迁移指南](doc/modules/migration/readme.md)。

### 接口与业务扩展

- 先查[路由注册器](pkg/core/controller/registry.go)和[通用参数约定](doc/api.md)。已有 query、create、update、update_by_filters 等能力时直接复用。保持现有路径、请求字段、响应结构和错误语义兼容。
- 在默认读写前后附加业务校验，优先用[服务回调](pkg/core/service/hook)。需要替换业务流程时参考 DefaultService 与 ServiceType。专用实体操作可用 controller.Publish，独立路由在模块 InitModule 注册，并检查[模块装配入口](pkg/module/init.go)。
- 同时检查单条、批量、条件更新和专用接口。避免某条路径跳过字段白名单、权限、事务或并发控制。外部副作用要考虑失败补偿和重复提交。

### 认证、授权与配置

- 附件上传统一使用 [File 上传接口](specs/file/api.md#file-上传接口) 或 Drive 上传接口。新增、替换或批量绑定时，业务服务端先校验目标写权限，再对新增的 file_id 调用 `file.CheckUploadPermission`，对 drive_id 校验 Drive 来源使用资格。已有附件的读取独立按业务授权。
- [文件访问授权](specs/file/design.md#业务授权)由受理预览或下载请求的业务接口负责。按当前 APP、业务记录、附件归属和用途鉴权后，从可信关联读取 `drive_id` 或 `file_id`，调用相应的内部 Go 签发函数。不同业务入口独立授权，禁止把内部签发函数直接发布为按任意 ID 获取 URL 的接口。

- [Auth 中间件](pkg/eta/middleware/auth.go)建立身份及 APP 上下文。[authorize](pkg/module/authorize) 和 [AuthFilter](pkg/eta/plugin/plugin_auth/auth.go) 提供授权关系及数据过滤。新增专用接口时核实其实际执行路径，验证无权限、管理员和跨 APP 场景。
- 配置优先复用 [setting](pkg/module/setting/config.go)。检查[默认配置注册](pkg/eta/datin/setting.go)、APP 范围、旧配置解析、配置更新后的缓存失效。公共扩展点应允许依赖方在自己的项目中接入实现。
- 仓库、示例、日志和测试输出避免包含真实密码、密钥、登录凭据或完整签名 URL。使用占位符和本地配置，勿提交 `config_local.yml`。前端静态配置对访问者可见。

## 测试用例与执行要求

**完成代码修改时，同步补充覆盖本次行为的测试并实际跑通。** 先列出要验证的行为，再选择合适的测试层次。同一需求可以同时包含函数测试和接口集成测试。

| 变更 | 推荐写法 | 项目实例 |
| --- | --- | --- |
| 纯函数、参数校验、驱动、错误处理 | 在对应包编写 `*_test.go`，使用表驱动子测试、`t.TempDir()`、`httptest.NewServer` 隔离依赖 | [Storage 驱动测试](pkg/common/storage/driver_test.go) |
| 路由、中间件、真实数据读写、事务、权限或回调 | 优先使用 [pkg/common/http_tes](pkg/common/http_tes) 走实际 Gin 请求链路，常放在模块的 `http_test.go` 并使用外部测试包 `xxx_test` | [健康检查](pkg/common/http_tes/health_test.go)、[配置 CRUD](pkg/module/setting/http_test.go) |

### 如何写 http_tes 集成测试

1. 优先使用仓库的 `.local/config_local.yml` 和维护者已通过 `.local/docker-compose.yml` 启动的 PostgreSQL、Redis。直接运行相关测试，不重复创建实例，不停止或重置已有服务。新环境按 [README](readme.md#快速开始) 准备。导入该包即会在 [init](pkg/common/http_tes/before.go) 中[加载配置](pkg/common/http_tes/config.go)、注册路由并执行迁移。测试通过 httptest 请求进程内 Gin，无需单独启动 Eta。即使 `-run` 只匹配某个函数，同一测试二进制的包初始化仍会执行。
2. 用 [http_tes.Call](pkg/common/http_tes/http.go) 传入一个或多个 `HttpCase`。指定 Method、Path、Headers、Body 和 HttpCode。默认方法 POST、默认 HTTP 状态 200。通用操作可复用 [Create](pkg/common/http_tes/create.go)、[Query、Modify、Integration](pkg/common/http_tes/query.go)，先核对请求方法和返回结构。
3. 通过 `ResponseDest` 传入完整响应结构体的指针，或用 `ValidateFunc` 断言。Call 会校验 HTTP 状态，业务结果还需显式检查 success、code、关键字段、受影响行数和最终数据状态。仅填写 HttpCase.Code、Message 或打印响应无法完成这些断言。
4. Call 默认补充 Authorization。测试无登录请求时使用 `PerformRequest` 并省略凭据。测试不同权限时显式传各自的测试身份，避免在并行用例中修改全局 LoginToken。二进制响应、HEAD 和响应头可直接检查返回的 Recorder。
5. 写入用例使用独立数据、唯一名称和 `t.Cleanup`。创建成功后立刻登记清理，仅清理本用例的数据。分别验证成功、拒绝、参数边界、重复请求和失败后的数据状态。涉及权限时覆盖不同角色与 APP。避免在日志中打印敏感响应。

例如，验证健康检查的原始响应可以这样写。该例放在导入 `http_tes` 的外部测试包中。

```go
func TestHealth(t *testing.T) {
    w := http_tes.PerformRequest(http.MethodGet, "/health", nil, nil)
    require.Equal(t, http.StatusOK, w.Code)
    var result struct {
        Message string `json:"message"`
    }
    require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
    require.Equal(t, "ok", result.Message)
}
```

### 运行和排查

- 修 Bug 时先补能复现问题的回归用例。新增功能至少覆盖正常路径和相关异常路径，再根据风险补充并发、取消、幂等、兼容性和资源回收场景。
- 对改动的 Go 文件执行 `gofmt -w`。先跑相关用例，再跑受影响的包与调用方。使用 `-count=1` 确保实际执行，并发逻辑可加 `-race`。多个包共享同一测试库时可用 `-p 1` 避免同时迁移。
- 失败时区分代码、测试数据、配置和外部依赖问题，定位并修复后重跑。检查目标用例确实执行，不能通过删除断言、跳过失败用例或只编译来宣称通过。环境受限时完成可运行的测试，说明剩余阻塞与未验证范围。

```sh
go test ./pkg/common/storage -run '^TestStorageLocalStream$' -count=1
go test ./pkg/common/http_tes -run '^TestHealthDependencies$' -count=1
go test ./pkg/module/setting -run '^TestCRUD$' -count=1
```

## 验证与交接

- 文档变更检查相对路径、章节锚点、示例和索引。提交前查看 `git diff --check`、`git diff` 与 `git status --short`，另行检查未跟踪文件。
- [specs/](specs/readme.md) 维护需求和技术设计。模块 tasks.md 记录任务完成情况、实际验证命令、结果及未覆盖项。开发计划记录跨模块阶段、下一步和阻塞项。推进计划后更新接续点，阶段变化时同步总览。只有完成对应验证后才勾选任务。
- 功能对外可用后，更新 [doc/](doc/readme.md) 使用指南和相关 [skills/](skills/readme.md)，同步索引。交付说明应列出本次变更、验证结果和遗留风险。

## 文档与接口交付规范

- 独立文档目录统一使用小写 `readme.md` 作为入口，介绍内容、阅读顺序、子文档及关联文档。Skill 定义文件保留工具约定的 `SKILL.md`。

- 正式文档同时面向开发者与 AI。以实际注册、参数绑定、服务实现和测试响应为准。区分已验证、实现待验证、预留、废弃四种状态。不要从路由存在推断功能可用。
- [通用 API](doc/api/readme.md)按操作独立维护，公共字段、分页、排序、递归与 Filters 统一引用。普通模块在 doc/modules/<模块>/ 中列出 BaseUrl、实体字段、开放操作和差异。字段注明 JSON 类型、必填时机、默认值、可空性、读写及过滤限制、敏感信息、关联和枚举。仅有标准行为的模块可合并到 readme.md。
- 专用接口逐项描述地址、方法、媒体类型、认证与数据权限、路径和请求参数、默认值与组合限制、响应字段、错误处理、幂等性、副作用、多场景示例。与通用操作同名也须核对实际处理器。复杂模块补 examples.md 和 development.md，说明前端调用顺序、Go 集成及权限边界。
- 同步更新 [OpenAPI](openapi/readme.md)、对应 Skill、导航及 specs 进度。保持旧链接可达。公共契约修改运行 `./openapi/build.sh` 与 `./openapi/build.sh --check`。生成文件从源头修改，Skill 自带必要参考，不依赖源码目录。
- 验收时检查 Markdown 链接、示例 JSON、安装后引用和真实接口响应，覆盖成功与失败。动态表使用目标 APP 实际 code 和字段。示例仅使用脱敏数据，写入测试限制在隔离数据内。
- Python 工具优先使用 pyenv 当前解释器，依赖交给 uv 管理。禁止为文档构建切换全局 Python 或将依赖安装进 pyenv 基础环境。openapi 依赖变更同时更新 uv.lock，运行命令见[构建说明](openapi/readme.md)。
