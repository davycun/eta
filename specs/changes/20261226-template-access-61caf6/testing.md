# 模板权限验收记录

测试使用工作树配置、Go 1.27.4、PostgreSQL 和 Redis DB 8。基线执行计划所列三个 HTTP 用例通过。增加 type 后首次运行发现存量 APP 缺列，使用 /app/migrate 对测试 APP 执行两次数据库迁移，核对 type 与 h_type。未连接线上环境。

| 需求 | 用例与实测 |
| --- | --- |
| FR-001 | TestTemplateMemberAccess、TestTemplateAccess、TestTemplateDefinitionScope 验证普通成员创建、创建者授权和撤销、禁止自授、角色与部门分别授权。TestTemplateAppIsolation 使用事务内两个 PostgreSQL schema，复用用户、模板 ID 和 code，依次允许、拒绝、允许，最后回滚。 |
| FR-002 | TestTemplateDefinitionScope 覆盖列表计数、历史结果范围、批量修改与删除混入越权记录返回 403、条件更新后分别查库。 |
| FR-003 | TestTemplateAccess 验证默认 CRUD、本人查询与计数、兼容表名、混合删除拒绝、条件修改、Create 规则不符时无新增、配置未匹配时拒绝、管理员可读全部。 |
| FR-004 | TestTemplateAccess 覆盖私有拒绝、管理员改为公开、匿名和无 Read 成员提交、只返回影响行数、缺 APP、错误 Token、伪造身份、超量、频率阈值和非新增拒绝。直接改库转私有后旧缓存不能继续写入。 |
| FR-005 | TestTemplateAccess 组合事务先新增再越权查询，核对行数未增加。TestGenericImport、TestGenericExport 为操作员显式授予 Read，核对导入、导出和撤权后下载返回 403。 |

回归中发现动态请求携带的模板上下文影响静态操作日志，已限定服务目标。旧事务用例改为实际路由及 table、indexes 字段。修复旧模板加密算法存在性判断、测试字段拼写及验签结果向布尔指针赋值时的 panic。签名用例验证结果类型，未验证全部算法和加密存储能力。

未验证其他数据库方言、真实外部代理、多节点限流、高并发撤权竞态及自定义服务绕开默认 Hook 的行为。跨 APP 用例为服务层隔离测试，未启动第二套 HTTP 部署。

## 回归命令

- 计划的三个基线用例通过。执行 `go test -p 1 ./pkg/module/template/... ./pkg/module/authorize/... ./pkg/module/integration/... ./pkg/eta/middleware ./pkg/eta/plugin/plugin_auth ./pkg/eta/plugin/plugin_crypt ./pkg/module/menu/... ./pkg/core/controller ./pkg/core/service/... -count=1`，有测试的包除 hook 外均通过，无用例的包仅编译。hook 旧 TestType 对未配置实体取表名导致空指针，补齐 EntityConfig 和断言后，`go test -p 1 ./pkg/core/service/hook -count=1` 全包通过。
- `go test -p 1 ./pkg/module/file -run 'Import|Export' -count=1` 通过，随后与 hook TestType 一起复测通过。测试在工作树隔离库执行，新增用例清理自身记录或回滚，未清空共享缓存。旧有集成用例可能在隔离库保留测试表。

## 文档、契约及交付检查

- ./openapi/build.sh 和 ./openapi/build.sh --check 通过，80 个操作、78 个 Markdown 文件。检查生成 JSON，只有 /data/{code}/create 声明 PublicApp。
- node --check skills/eta-template/scripts/provision.mjs 及 node --test skills/tests/*.test.mjs 通过，14 项模拟测试。使用 skills/install.py both 在新临时目录安装 eta-template 和 eta-api，核对两套目录、脚本、引用及公开填写说明。未使用线上凭据建表。
- 沿用现有 Template、History 和 Auth2Role 注册、Located、迁移顺序与 API 发布设置。无新增实体或专用路由。通用 Hook 在加载旧值前执行权限检查，模板操作和普通字典导入导出分别验证。gofmt、git diff --check、未跟踪文件和暂存检查见交付简报。

## 评审调整 · Gin 路由常量

FR-004、FR-005 使用 pkg/eta/constants/route.go 中的参数名与路由模式。执行 `go test -p 1 ./pkg/module/template/data ./pkg/module/file -run '^(TestTemplateCodeRouting|TestTemplateAccess|TestGenericExport)$' -count=1`，两包通过。再使用 Go -overlay 将 route.go 中 TemplateDataParam 单独替换为 name，原命令两包仍通过。业务字段 Code、实际请求路径、文档与 OpenAPI 无变化。
