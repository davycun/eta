# 自定义 SQL 实施计划

依据 [需求说明](requirements.md) 的 FR-001 至 FR-015，交付 PostgreSQL 只读查询、预定义报表管理、在线工作台和 AI Skill。保留现有通用接口行为。Template 的全局授权改造由另一需求负责。

## 阶段与任务

按下列顺序推进。每项实现同时补对应测试，验证后再勾选。拟用 pkg/module/customsql、demo/sql-workbench 和 skills/eta-sql 作为交付目录。目录名及下述实现选择为计划建议。

### 一、设计与可行性验证

- [x] T001 FR-001 至 FR-015 对照模块注册、APP 选库、菜单鉴权、RBAC、缓存和任务链路，在 doc/modules/customsql 编写设计、数据模型和接口参考，在需求中记录测试。确定请求响应、错误、权限矩阵、资源默认值、迁移与停用方式，列出各 FR 的成功及拒绝用例。
- [x] T002 FR-001、FR-003、FR-007、FR-015 用 PostgreSQL 样例验证候选 SQL 解析器能区分真实物理表、别名、CTE、引号和嵌套查询。核对依赖许可、Go 构建及下游兼容性。记录支持范围和不能可靠判断时的拒绝策略，验证实际执行对象与授权对象一致。

### 二、只读查询与即时查询

- [x] T003 FR-001、FR-007、FR-010 实现 SQL 注释条件、命名参数、类型校验和上下文绑定。覆盖缺参数、空值、false、零值、未配对注释、字符串内伪指令及客户端覆盖上下文。参数值不得成为可执行 SQL 片段。
- [x] T004 FR-001、FR-003、FR-015 对条件展开后的单条查询提取全部物理表并批量鉴权。拒绝非模板、跨 APP、来源不明、写入型 CTE、多语句、锁定和副作用调用。使用隔离的测试授权结果覆盖允许、拒绝、错误。数据库只读约束作为第二层校验。
- [x] T005 FR-001、FR-004、FR-005 实现当前 APP 内的受限查询、稳定结果列、分页和可选总数。默认 1,000，超过 10,000 按 10,000 计算偏移，保留原始 LIMIT 与聚合语义。验证超时、取消、并发和体积限制均释放资源，失败不返回残缺结果。
- [ ] T006 FR-001、FR-006、FR-015 实现独立即时查询入口和功能授权，覆盖未登录、无功能权限、空菜单配置及跨 APP 同名表。占位期间仅在隔离开发环境验证，默认注册不得让固定放行的函数成为实际授权依据。

### 三、预定义查询与运行管理

- [x] T007 FR-002、FR-006、FR-012 实现目录与查询定义的注册、迁移和管理，约束 APP 内 code 唯一。分别验证源码读取、使用、编辑、删除和目录可见性，拒绝循环移动、跨 APP 引用和删除非空目录。
- [ ] T008 FR-002、FR-003、FR-006、FR-011 实现草稿调试、完整发布快照、历史和回滚。保存与发布检查全部潜在表，执行只检查本次引用表。发布与回滚各自鉴权，回滚生成新版本。验证并发发布、失败保留旧版本、ID 与 code 一致及仅有 Usage 的用户不能取得源码。
- [ ] T009 FR-003、FR-005、FR-014 接入默认关闭的结果缓存。每次读取前重新鉴权，按 APP、身份、上下文、版本、参数、分页和总数选项隔离。验证到期、撤权、发布、回滚、时间相关查询及缓存故障。
- [ ] T010 FR-005、FR-013 覆盖即时、预定义、草稿、导出和缓存路径的执行日志与受控检索。验证耗时、行数、版本、拒绝原因、清理策略和跨 APP 隔离，检查敏感字面量、参数及结果不落日志。
- [ ] T011 FR-003、FR-008、FR-011 复用 DataTask 与通用导出文件能力，为多表结果适配列及分批取数。固定提交时的查询版本和参数，后台取数与下载重新核权。验证 XLSX 空表、同名列、排序、跨批无遗漏、独立限额、失败清理与撤权拒绝下载。

### 四、工作台与 AI

- [x] T012 FR-009、FR-012、FR-013 实现独立在线工作台，覆盖授权表与字段浏览、目录、编辑与调试、分页结果、发布回滚、缓存配置、日志及导出下载。用开发者和仅执行用户分别完成浏览器验收，检查无权操作和异常提示。
- [ ] T013 FR-002、FR-006、FR-009 交付 eta-sql Skill、调用示例和脚本测试。使用相同登录身份对比工作台、HTTP 和 AI 的结果、分页与拒绝行为，验证脚本不输出凭据。

### 五、真实联调与交付

- [ ] T014 FR-003、FR-006、FR-008、FR-014、FR-015 接入正式 Template 公共函数，移除临时函数和占位测试。以创建人、获授权人、未授权人和撤权用户验证动态分支、批量物理表、授权服务异常、缓存及导出。通过后才开放正式入口。
- [ ] T015 FR-001 至 FR-015 在独立 PostgreSQL 与 Redis 配置下运行回归，记录环境、命令、结果及未验证项。核对 APP 隔离、资源回收和下游项目接入，更新 doc、OpenAPI、对外 Skill 与索引，完成代码审查和需求逐项验收。

## 依赖与调整

- T001、T002 优先确定公共契约。T003 至 T013 可使用隔离测试替身推进。T014 依赖 Template 的正式授权实现，未就绪时保留联调缺口，不以固定 true 的结果签收权限。
- T011 先核对当前基线的 pkg/core/service/export_query.go 和 export_excel.go。通用实体查询的过滤与分批假设不直接套用到聚合报表。无法稳定分批时须确定保持完整结果的方案再交付。
- T012、T013 可在 HTTP 契约确定后独立验证，最终均须接真实后端。涉及公开兼容性、授权边界或需求范围变化时重新评审。

## 验证与交付记录

以下为计划命令，待相应目录和测试就绪后运行。集成测试先核对本工作树 .local/config_local.yml，仅清理本轮创建的数据。

| 检查 | 命令或验收依据 |
| --- | --- |
| SQL 单元与集成 | `go test -p 1 ./pkg/module/customsql/... -count=1` |
| 依赖回归 | `go test -p 1 ./pkg/module/template/... ./pkg/module/authorize/... ./pkg/core/service/... -count=1` |
| 工作台与 Skill | `npm --prefix demo/sql-workbench test`、`node --test skills/tests/*.test.mjs` 和双身份浏览器验收 |
| 契约与交付 | `./openapi/build.sh`、`git diff --check`、`git diff`、`git diff --cached`、`git status --short`，另查未跟踪文件与敏感信息 |

执行结果及基线失败见[验证记录](testing.md)。

## 确认记录 · 2026-12-25

用户确认实施计划并要求开始执行

## 当前进度

见[验证记录](testing.md)。后端、工作台、[模块文档](../../../doc/modules/customsql/readme.md)、[AI Skill](../../../skills/eta-sql/SKILL.md) 和 17 个 OpenAPI 操作已落地。未勾选任务已实现部分路径，尚缺真实授权、长时任务清理与跨端验收。T014 等待独立 Template 实现。T015 保留基线失败和未验收范围。

导出采用单个只读快照流式写入，避免跨批排序变化。复用 DataTask 类型及通用工作簿写入函数，任务和缓存均在单进程，任务不具备跨实例恢复能力。模块随 Eta 启动，使用统一 APP 迁移。联调期除占位函数外另查模板归属及授权，正式权限验收仍待 T014。


## 接口验收对照

| 方法 | 路径 | 操作 | 需求 | 资源权限 |
| --- | --- | --- | --- | --- |
| POST | `/sql/tables` | [浏览模板表](../../../doc/modules/customsql/api.md#tables) | FR-003、009、015 | 表可读 |
| POST | `/sql/query` | [即时查询](../../../doc/modules/customsql/api.md#query) | FR-001、003、004、005、007、010 | 即时查询菜单和最终表权限 |
| POST | `/sql/folder` | [创建或移动目录](../../../doc/modules/customsql/api.md#folder) | FR-012 | 新建需菜单，修改限本人 |
| POST | `/sql/save` | [保存完整草稿](../../../doc/modules/customsql/api.md#save) | FR-002、006、007、011 | 新建需菜单，修改需 Edit，校验所有分支表 |
| POST | `/sql/debug` | [调试已存草稿](../../../doc/modules/customsql/api.md#debug) | FR-003、007、010、011 | Edit 和最终表权限 |
| POST | `/sql/publish` | [发布草稿](../../../doc/modules/customsql/api.md#publish) | FR-006、011 | 独立发布菜单、Edit 和全部分支表权限 |
| POST | `/sql/list` | [浏览目录和查询](../../../doc/modules/customsql/api.md#list) | FR-002、006、012 | Read 或 Usage 可见查询摘要 |
| POST | `/sql/detail` | [读取草稿](../../../doc/modules/customsql/api.md#detail) | FR-002、006 | Read |
| POST | `/sql/execute` | [执行发布版](../../../doc/modules/customsql/api.md#execute) | FR-002、003、004、005、006、014 | Usage 和最终表权限 |
| POST | `/sql/history` | [查看发布记录](../../../doc/modules/customsql/api.md#history) | FR-006、011 | Read |
| POST | `/sql/rollback` | [从历史版本发布](../../../doc/modules/customsql/api.md#rollback) | FR-006、011 | 独立回滚菜单、Edit 和全部分支表权限 |
| POST | `/sql/export` | [提交报表导出](../../../doc/modules/customsql/api.md#export) | FR-008 | 导出菜单及对应 query 或 execute 权限 |
| POST | `/sql/progress` | [查看本人任务](../../../doc/modules/customsql/api.md#progress) | FR-008 | 当前 APP、部门、提交人一致，仍具备导出及来源权限 |
| POST | `/sql/download` | [下载最终文件](../../../doc/modules/customsql/api.md#download) | FR-008 | 与 progress 相同，另需下载菜单 |
| POST | `/sql/logs` | [检索执行日志](../../../doc/modules/customsql/api.md#logs) | FR-013 | 日志菜单可读当前 APP 日志 |
| POST | `/sql/delete` | [删除查询](../../../doc/modules/customsql/api.md#delete) | FR-002、006、011 | Delete |
| POST | `/sql/remove_folder` | [删除空目录](../../../doc/modules/customsql/api.md#remove_folder) | FR-012 | 仅创建人 |

查询定义对应 FR-002、006、007、014，版本对应 FR-011，目录对应 FR-012，日志对应 FR-013。


## 文档流程调整

维护者确认在当前工作树统一整改。需求记录保留四页，模块六类正式说明按包路径维护，AI 调用参考随构建生成，历史模块逐步迁移。

后续新需求和模块默认不交付 demo 程序。本需求已有 SQL 工作台保留，后续验证沿用现有测试。
