# 自定义 SQL 验证记录

测试采用本工作树 .local/config_local.yml 的本地 PostgreSQL 和 Redis DB 6。以下记录区分实际数据库、Eta HTTP 中间件、模拟授权和浏览器模拟接口。

## 成功与拒绝路径

| 需求 | 实测 | 尚待验证 |
| --- | --- | --- |
| FR-001、003、007、010 | TestCompile、TestBind、TestParameterBoundaries 通过。JOIN、非递归 CTE、嵌套表、引号、动态分支、空值与 false、命名绑定、上下文覆盖拒绝。写入、多语句、锁定、副作用调用、未知来源拒绝 | 正式表授权 |
| FR-004、005 | TestPage、TestPG、TestResourceLimits 通过。10003 行输入，第 2 页请求 10001 得到 3 行。LIMIT 50 每页 20 第 3 页有 10 行。聚合仍计入 10003 行。超大响应、取消和并发已满拒绝 | 持续压力及完整超时测试 |
| FR-002、006、011、012 | TestLifecycle、TestRepeatMigration 通过。两次迁移在同一新建 schema 中成功后回滚。目录环路、非空删除、重复 code、未发布调用、跨 APP 及仅 Usage 读取源码均被拒绝。验证 V1、草稿、V2 和回滚 V3 | 并发发布、多实例及真实角色关联 |
| FR-008、013、014 | 临时表导出 XLSX 打开后含表头及十行。验证缓存命中、撤权拒绝、日志两条、下载资格撤销。日志仅存元数据 | 任务过期清理、真实撤权、长时缓存及日志保留期 |
| FR-009 | 工作台 2 项测试、技能套件 11 项测试通过。临时无头 Chrome 使用模拟接口验证开发者加载源码和历史、仅执行用户不显示源码、两者执行并展示结果。安装器 both 通过 | 工作台与技能同身份真实端到端 |
| FR-015 | TestSQLHTTP 经正常启动和 /app/migrate 两次迁移，验证四个 EntityConfig、17 个未登录 401、非模板 403、真实模板查询、目录和版本管理、异步导出、下载与 XLSX 单元格 | Template 正式授权和多身份撤权尚待联调 |

## 框架接入回归

| 用例 | 任务和需求 | 输入和预期 | 实测 |
| --- | --- | --- | --- |
| TC-01 | T007、T008 / FR-002、011 | 指定同一 APP 连续迁移两次。四表可用，草稿和快照均为不可空 text，版本与编码各有唯一约束 | TestSQLHTTP 核对 EntityConfig、information_schema 与 pg_indexes，通过 |
| TC-02 | T006 / FR-001、003 | 匿名访问全部 17 个操作应拒绝。登录后读取本轮模板返回 sale，读取 t_sql_query 拒绝 | 分别为 401、200、403 |
| TC-03 | T008、T011 / FR-008、011 | 未发布执行应失败。发布、回滚后按 code 导出，下载文件中 A2 应为 sale | 400，随后成功下载并通过 excelize 读取 A2 |
| TC-04 | T013、T015 / FR-009 | 比对 Gin、接口设计和 OpenAPI 路径，解析两份设计的 JSON 示例 | 三处均为 17 个 POST，35 段 JSON 语法有效 |

## 命令与结果

- `ETA_SQL_TEST=yes go test -count=1 ./pkg/module/customsql -v` 8 项通过，另有带标签的 HTTP 测试。重复迁移最初使用 pg_temp 别名，临时表不属于 GORM 查询的 BASE TABLE，改为普通 schema 的事务回滚测试后通过。
- `ETA_SQL_TEST=yes go test -tags eta_sql_integration ./pkg/module/customsql -run '^TestSQLHTTP$' -count=1` 通过。测试只允许独立工作树前缀并清理随机创建的表。
- `ETA_SQL_TEST=yes go test -p 1 -count=1 -tags eta_sql_integration ./pkg/module/customsql ./pkg/module/menu ./pkg/module/menu/menu_srv ./pkg/core/service ./pkg/module/template/... ./pkg/module/authorize/...` 整体失败。SQL、菜单、通用服务、Template 根包、authorize/auth 通过。template/data 的 TestData_Create 在 temlate_create_test.go:433 断言空 result 时 panic。以 c5a4560 的 go.mod、go.sum 和相关 Go 文件用 go test -overlay 复现同一失败。未修改无关测试。该包在 panic 后的用例不能计为通过。
- `go test -count=1 ./pkg/module/template/data -run '^Test(DocumentedTemplate|TemplateCodeRouting|TemplateMemberAccess)$'` 通过。
- `npm --prefix demo/sql-workbench test`、`node --test skills/tests/*.test.mjs`、`skills/install.py both` 临时安装、`./openapi/build.sh` 和 `./openapi/build.sh --check` 通过。契约总计 80 个操作、78 个 Markdown 文件。
- 已检查 gofmt、git diff、git diff --cached、git diff --check、未跟踪文件及敏感项。仅引用本机配置路径，未提交凭据。


## 文档与协作规范回归

- change-management 的 test_change.py 在临时 Git 仓库运行 13 项通过，确认两次确认流程保留，技术专题不再写入需求目录。
- OpenAPI 生成及 --check 通过，80 个操作、78 个 Markdown 产物。临时安装 eta-sql 到两种客户端后对比文件一致，脚本语法通过。新增包内链接与路径覆盖测试后技能套件 12 项通过，工作台 2 项通过。
- customsql 正式文档的路由与 Gin 及 OpenAPI 一致，JSON 和 JS 示例语法检查通过，Go 示例已编译。示例未逐项连接实际部署，Mermaid 未做视觉验收。此次文档调整未改 Go 后端，沿用前述 HTTP 验证记录。


## 2026-12-26 接口文档验收

按 File 结构重写 17 个专用操作。技能套件 12 项通过，覆盖目录、逐操作 A–J 顺序、OpenAPI 请求字段、正文和 curl 一致性。17 段 curl 通过 bash -n，未对实际服务重放。构建与 --check 通过，Codex 和 Claude 临时安装包内容均与来源一致。
