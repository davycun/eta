# 菜单新页签实施计划

按[已确认需求](requirements.md)扩展 menu 模块。复用现有实体迁移、授权查询和缓存失效机制。外部客户端按文档接入，不修改 demo。

## 阶段与任务

- [x] T001 FR-001、FR-004 在 doc/modules/menu 说明字段、兼容性和导航行为。为 Menu 增加 blank 常量及可空 url 列，验证统一迁移后旧记录仍可读取。
- [x] T002 FR-002 追踪单条、批量和条件写入的 Hook，按每条记录更新后的 type 和 url 校验。覆盖只改类型、只改地址、未改地址和混合类型批次。非法输入返回错误并验证未落库。
- [x] T003 FR-001、FR-004 核对详情、列表、my_menu 树及缓存。验证新增和修改后返回正确地址，旧菜单、APP 隔离、授权、启停和排序保持原行为。
- [x] T004 FR-002、FR-003 用表驱动测试覆盖 HTTP(S)、站内相对路径、空值、危险协议及伪装跨站路径。在接入示例中验证加载时不打开、点击合法链接才打开新页签并隔离 opener。
- [x] T005 FR-001 至 FR-004 同步菜单指南、skills/eta-menu 和适用的 OpenAPI 生成源及产物，检查索引、示例和变更范围，按需求逐项记录结果。

## 验证与交付

执行 gofmt、`go test ./pkg/module/menu/... -count=1` 和受影响调用方测试。集成测试使用工作树本地配置及隔离的 PostgreSQL schema 和 Redis DB，仅清理本轮数据。按 openapi/readme.md 构建并检查契约。交付前检查 git diff、git diff --check、暂存及未跟踪文件，记录实际命令、结果和未覆盖范围。

## 风险与状态

部分更新可能缺少类型或地址，需结合原记录判断。浏览器与后端解析地址可能存在差异，前后端使用相同的拒绝样例。实测结果与未覆盖范围见下。

## 确认记录 · 2026-12-26

用户确认实施计划T001至T005

## 2026-12-26 验证记录

工作树 .local 配置，使用临时 GOCACHE 和 UV_CACHE_DIR。

- FR-001、FR-002：`go test ./pkg/module/menu/... -count=1` 通过。覆盖地址边界、类型转换、显式清空、保留旧地址及混合补丁。
- FR-001、FR-002、FR-004：`go test -tags integration -p 3 ./pkg/module/menu/... -count=1` 通过。PostgreSQL 和 Redis 下验证启动迁移、批量新增拒绝、列表、详情、树、更新和缓存刷新。仅冲突更新 url 曾错误返回成功，增加事务内校验后复测通过。条件更新拒绝后原值不变。
- FR-004：`go test ./pkg/module/authorize/auth -run '^TestAuth2Role$' -count=1` 通过，覆盖登录、部门角色与菜单过滤。未独立复测跨 APP、启停、排序或旧版数据库升级，沿用既有机制。
- FR-003：Node 模拟 window.open，验证页面和危险链接不打开、正常地址按点击调用并隔离 opener。未运行外部前端或真实浏览器。
- `./openapi/build.sh --check` 通过，80 个操作和 78 份 Markdown。静态契约不含 menu，更新菜单指南、eta-menu 和技能索引。gofmt 和 git diff --check 通过。
