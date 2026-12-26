# 模板与业务数据权限及匿名提交实施计划

依据 [已确认需求](requirements.md)，在当前 APP 内分别控制模板定义和业务数据。沿用现有 Auth2Role、Permission、服务 Hook 与模板解析能力。通用组件的调整须验证普通实体原有语义。无需依赖其他工作树。

## 阶段与任务

按下列顺序推进，各项实现与测试一起交付。计划确认后再开始 T001。

- [x] T001 FR-001 至 FR-005 在 doc/modules/template 补齐设计、数据模型与接口说明，列出身份、资源、操作、规则状态和预期结果。核对历史表、存量迁移、缓存失效、错误语义及下游扩展点，标明待验证项。先用现有成员用例建立基线。
- [x] T002 FR-001 以 APP 和模板 ID 解析权限。由服务端确定创建者，合并用户、角色、部门的有效授权，校验授权关系的增删改及批量入口。验证成员建表、管理员和创建者特权、冒认、提权、撤权、同用户跨 APP 访问。
- [x] T003 FR-002 在模板服务执行查询和结构变更前校验 Read、Edit、Delete。历史按所属模板授权。验证过滤早于分页和计数，指定 ID 混入越权目标时整批失败，条件写入仅作用于授权交集。检查失败后定义、历史和物理表均未变化。
- [x] T004 FR-003 在动态表服务按实际表名和操作检查规则。分别处理未配置、匹配、未匹配和加载失败。校验 Create 内容，限制读取和写入范围。以 d_tmp 验证仅限本人、只配 Read 仍可改删、未获模板 Read 即拒绝、创建者与 APP 管理员汇总全部数据。
- [x] T005 FR-004 增加 type 并验证存量默认 private。协调认证、菜单、模板解析和服务校验，仅允许 ready 且 public 的直接 POST 新增按公开规则提交。验证 X-App-Id、有效登录无 Read、配置 Create 后公开填写、无效 Token、身份伪造、条数与频率限制、最小响应、停用和转私有立即生效。其他匿名入口均拒绝。
- [x] T006 FR-002 至 FR-005 复核通用及专用入口。统一 code、兼容表名和组合事务的目标解析，逐项授权并验证失败回滚。导入逐行检查 Create，导出和下载按当前权限复核，撤权或范围收窄后不得获取旧范围的结果。验证忽略列表、请求参数和缓存不能放宽访问。
- [x] T007 FR-001 至 FR-005 执行单元、HTTP 集成和受影响调用方回归，记录命令、环境、预期、实测、失败修复与未覆盖项。覆盖普通实体和两个 APP 的同名模板。
- [x] T008 FR-001 至 FR-005 按实测更新模块文档、通用鉴权说明、OpenAPI 源及生成物、skills/eta-template 和索引。说明升级前补授 Read、按操作独立回退及公开提交例外，核对示例与建表脚本的权限提示。
- [x] T009 FR-001 至 FR-005 逐条对照验收标准审查差异、新文件、敏感信息和跨模块影响，交付验证记录、兼容风险与待处理事项。

## 验证与交付

使用本工作树 .local/config_local.yml，先核对 PostgreSQL 独立 schema、Redis DB 8、HTTP 8086 和监控 6066 的占用。集成测试串行运行，只清理本轮数据。计划执行以下命令，按实际变更补充受影响包。

```sh
go test ./pkg/module/template/data -run '^(TestTemplateMemberAccess|TestTemplateCodeRouting|TestDocumentedTemplate)$' -count=1
go test -p 1 ./pkg/module/template/... ./pkg/module/authorize/... ./pkg/module/integration/... -count=1
go test -p 1 ./pkg/eta/middleware ./pkg/eta/plugin/plugin_auth ./pkg/module/menu/... ./pkg/core/controller ./pkg/core/service/... -count=1
go test -p 1 ./pkg/module/file -run 'Import|Export' -count=1
./openapi/build.sh
node --check skills/eta-template/scripts/provision.mjs
git diff --check
git diff
git diff --cached
git status --short -uall
```

对修改的 Go 文件执行 gofmt。检查 OpenAPI 中匿名例外只适用动态新增，并以 HTTP 测试核对响应。脚本语法检查不替代行为验证。测试阶段在 testing.md 按 FR 记录证据。实际执行范围及结果见[验收记录](testing.md)。

## 风险与调整

- 现有用户角色缓存键传入用户 ID，需验证 APP 隔离及角色、部门、授权变化后的即时失效。权限查询异常不得当作未配置。
- 模板可指定物理表名，需验证成员不能借新建或修改模板绑定其他资源以取得权限。若涉及既有共享表归属变化，先提交维护者确认。
- 存量模板不自动补授 Read。升级前列出需要访问的成员和服务账号，由管理员核对授权。本次不操作线上数据，不增加匿名结构读取或问卷页面。

## 确认记录 · 2026-12-26

用户确认 T001 至 T009 实施计划并要求开始开发
