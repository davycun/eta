# Eta 开发协作指南

Eta 是供其他 Go 项目引入的开源框架。默认使用中文沟通和维护文档。
主要技术栈为 Go、Gin、GORM 和 Cobra。Go 与依赖版本以 [go.mod](go.mod) 为准。
开发时兼顾框架用户在独立项目中注册模块、配置服务和扩展实现的需求。

## 先确认任务

可以直接在主仓库 `main` 新建对话，无需先建工作树或另开会话。咨询、评审只读。开始新独立需求时，AI 按[新需求流程](.agents/skills/eta-change-management/SKILL.md#新需求起点)选位置：在主仓库用 `start` 创建，在 Orca 等工具预建的空闲独立工作树用 `adopt` 原地登记。已有需求回原工作树接续。每个独立需求一个工作树，同一时间只允许一个主开发会话写入。主仓库保持在 `main`。

先按风险和规模分流，旧记录沿用原流程。未明确分级时按 Large 处理。等待确认时不越阶段。详见[阶段规则](.agents/skills/eta-workflow/SKILL.md#按当前阶段推进)。

1. 以用户当前目标和已确认的设计为准。只讨论时先给分析与建议，避免直接落地未定方案。
2. 修改前运行 `git status --short`，保留现有修改和未跟踪文件。只改与任务有关的内容。
3. 接续时优先采用用户指定的需求，其次是当前会话任务，再按[分支定位](.agents/skills/eta-change-management/SKILL.md)读取本需求接续点。分支与任务冲突或目标不明时先核对，不按姓名或全局计划猜测。
4. 需求、文档和实现有冲突时先核对事实。影响公开兼容性、数据归属、权限边界或不可逆迁移的未决选择，说明影响并请维护者确认。已确认的决定直接沿用。

## 按需使用项目 Skill

[.agents/skills/](.agents/skills/) 指导维护 Eta 本身，随仓库版本管理。
[skills/](skills/readme.md) 发布给依赖 Eta 的项目，用来调用 Eta。两处用途分开。

按下表选取本次任务涉及的 Skill，读取对应的 `SKILL.md`。
工具无法自动发现时，直接读取链接文件。只在需要具体步骤、示例或模板时打开对应资源。
不要在会话开始时批量加载所有 Skill、参考资料和历史计划。

| 当前任务 | 项目 Skill |
| --- | --- |
| 创建需求、分支识别、任务状态、交接与归档 | [eta-change-management](.agents/skills/eta-change-management/SKILL.md) |
| 任务分级、确认节点、接续计划与验收 | [eta-workflow](.agents/skills/eta-workflow/SKILL.md) |
| 理解框架、定位启动与请求链路、判断代码归属 | [eta-architecture](.agents/skills/eta-architecture/SKILL.md) |
| 编写或修复 Go 模块、实体、路由、回调及迁移 | [eta-module-dev](.agents/skills/eta-module-dev/SKILL.md) |
| 编写、执行或排查单元测试与集成测试 | [eta-testing](.agents/skills/eta-testing/SKILL.md) |
| 创建或维护 doc 下的指南、接口参考和示例 | [eta-doc-writing](.agents/skills/eta-doc-writing/SKILL.md) |
| 维护 HTTP 契约、生成通用操作页、校验 OpenAPI | [eta-openapi](.agents/skills/eta-openapi/SKILL.md) |
| 研讨需求、记录设计、拆解任务和验收条件 | [eta-spec-writing](.agents/skills/eta-spec-writing/SKILL.md) |
| 编写、安装或验收对外提供的 Skill | [eta-skill-writing](.agents/skills/eta-skill-writing/SKILL.md) |
| 审查改动、排查跨模块风险或执行功能验收 | [eta-code-review](.agents/skills/eta-code-review/SKILL.md) |

任务跨多个阶段时，随进度补读对应 Skill。例如修复模块缺陷时结合开发与测试规范，
若对外契约也变化，再按文档和 OpenAPI 规范同步。局部文档修改只查对应专题。

## 仓库导航

| 位置 | 用途 |
| --- | --- |
| [cmd/server](cmd/server) | 启动与生命周期 |
| [pkg/common](pkg/common) | 上下文、数据库适配、缓存、存储等基础能力 |
| [pkg/core](pkg/core) | 通用实体、控制器、服务和 Hook |
| [pkg/eta](pkg/eta) | 实体注册、中间件、插件与配置装配 |
| [pkg/module](pkg/module) | 业务模块与专用接口 |
| [specs](specs/readme.md) | 需求、设计、计划及验收记录 |
| [doc](doc/readme.md) | 使用说明、前端示例与 Go 集成 |
| [openapi](openapi/readme.md) | HTTP 契约及构建工具 |
| [demo](demo) | 存量示例项目，仅在用户明确要求时新增或修改 |

## 开发底线

- 新需求和新模块默认不在 `demo/` 下开发程序，也不以交付演示程序作为验收条件。调用示例按需写入模块文档，功能通过测试验证。
- 开发前对照同类模块，逐项执行[模块清单](.agents/skills/eta-module-dev/SKILL.md#模块合规清单)。普通实体必须使用 BaseEntity 和 EntityConfig，接入统一迁移与初始化。优先通用 CRUD 和 Hook。特例记录理由，偏离框架架构或公共机制先由维护者确认。
- 按请求或任务选择 APP 和数据库。保持缓存、权限、事务及关联资源的数据隔离。
- 检查单条、批量、按条件和专用入口。登录成功不能代替业务数据授权。
- 保持公开路径、字段、响应和错误语义兼容。对外扩展优先使用已有注册机制。
- 不提交本地配置、密码、密钥、令牌或完整签名地址。日志、示例和前端静态资源也须脱敏。
- 修改代码必须补充覆盖相关行为的测试并实际运行。修复缺陷先复现，再验证修复和受影响调用方。
- Go 代码执行 `gofmt`。本地集成测试复用已有 PostgreSQL、Redis 和 `.local/config_local.yml`，只清理本轮测试数据。
- Python 采用 pyenv 当前解释器，依赖交给 uv 管理。不要修改全局解释器或向基础环境安装项目依赖。
- 正式说明按 [六类文档分工](.agents/skills/eta-doc-writing/references/module-structure.md) 维护，参考 [customsql](doc/modules/customsql/readme.md)。设计阶段起直接写 doc/modules/<Go 包路径>/，需求目录只留需求、计划、接续和验证记录。以实际实现和测试记录区分已验证、待验证、预留及废弃能力。

## 交付前

1. 核对需求和影响范围。功能或接口变化时同步相关规格、文档、OpenAPI、对外 Skill 和索引。
2. 已登记的任务在[独立需求](specs/changes/readme.md)维护自己的进度、下一步及验证记录。项目里程碑和跨需求依赖变化才更新[路线图](specs/plan.md)。
3. 检查 `git diff --check`、`git diff`、`git status --short`，另查新文件、暂存内容和敏感信息。
4. 提交、推送或提 PR 前，逐一核对本对话涉及的工作树、分支、差异和授权范围。交付后逐项核对提交、远端和 PR，列明未完成项。不要顺带提交其他对话的修改。
5. 完成开发后用中文简报修改内容、验证结果、文档同步、待处理事项。注明未验证范围及原因，不把未执行的检查写成通过。
