# Drive 开发任务

[模块入口](readme.md) · [需求总览](../readme.md) · [开发计划](../plan.md)

## 文件与目录管理

依赖 [File 基础能力](../file/tasks.md#file-基础能力)及[分片与续传](../file/tasks.md#分片与续传)。

- [x] 注册 t_drive，确认目录重名策略、移出所需权限和通用更新字段白名单。
- [ ] 逐项验证[框架授权行为](permissions.md#开发前需要验证的框架行为)，修正经测试确认的问题，回归其他模块。
- [x] 实现个人根目录、团队根目录、与我共享、继承与中断，以及查询、目录写入和附件选择的管理员审计。
- [x] 在 Go 层实现目录查询、当前视图搜索、权限过滤后计数和分页。
- [x] 实现团队与个人共享的授权、撤权及审计，验证通用授权接口不会绕过 Drive Admin。
- [x] 补齐上传失败的管理员审计，验证外层事务回滚后仍保留失败记录。
- [ ] 确认[接口草案](api.md)中的枚举、字段、错误码与专用路由，补充前端调用示例。
- [x] 实现目录新建、自动编号、重命名、移动、切换继承和批量更新的 Go 函数。
- [x] 接入目录查询、新建、重命名、移动、授权和撤权 HTTP，防止循环引用和越权更新。
- [x] 接入文件复制和删除。
- [ ] 验证[权限场景](permissions.md#验收场景)，包括批量操作和跨 APP 拒绝访问。
- [x] 接入[目录上传](api.md#目录上传)，复用 File Go 函数并返回 drive_id。验证目录授权和重复完成幂等。
- [x] 实现 drive.CheckFilePermission，验证批量选择及 Read 与 Usage 组合。
- [x] 实现 [Drive 内部签发函数](api.md#内部签发函数)，验证当前 APP 解析、目录拒绝、用途与模式传递、缺失关联处理。不得发布裸签发路由。
- [x] 实现 Drive 自身的访问接口，先校验 Read、Usage 和数据范围，再调用内部函数。
- [x] 用示例业务执行[跨入口验收](permissions.md#跨入口验收)，验证两种依赖、反向撤权、伪造附件关联和拒绝时不签发。

## 发布验收

- [x] 验收目录文件和业务附件两种入口，验证解除目录引用后仍被业务使用的文件不会被清理。
- [ ] 执行[功能验收](requirements.md)，记录兼容性测试结果及未验证的存储环境。
- [ ] 发布后补齐 doc/modules/drive/examples.md、skills/eta-drive 及其索引，同步模块入口和需求总览。
- [ ] 通过集成测试和调用脚本验证 File、Drive 接口和 Skill，覆盖上传、目录授权与受控下载。

## 验证记录

### 2026-12-21 · 目录写入与权限

使用本地配置中的 PostgreSQL 和 Redis。Drive 测试数据在事务中回滚，文件读取使用临时本地磁盘。

- `go test ./pkg/module/drive -count=1` 最初复现数据范围和直接授权分别多返回一条记录。修复后验证列表及总数、两种条件取交集。通用事务入口按表名或配置名拒绝未开放 API 的 Drive 和 File 实体。
- `go test ./pkg/module/drive -race -count=2 -shuffle=on` 两轮通过。覆盖角色与部门授权合并、撤权、继承中断、直接授权、数据范围、APP 上下文不一致、目录同名、越权批量回滚、移动扩大权限、版本冲突及目录环。
- `go test -p 1 ./pkg/module/drive ./pkg/module/file ./pkg/module/setting ./pkg/module/authorize/auth -count=1` 四包通过。回归中修正授权测试使用的部门地址、主部门嵌入字段映射及菜单通知查询用户 ID 的方式。登录后检查主部门 ID，验证切换部门后的菜单权限。
- [File 的 TestBusinessAccess](../../pkg/module/file/http_test.go) 使用真实逻辑记录和物理文件。无 Drive 权限的用户无法直接选择该文件，模拟已获得合同授权后可经 Drive 或 File 内部签发并用临时 URL 取回内容。合同鉴权仍由示例假设，未实现合同模块。目录、无 file_id、未知记录和不匹配 APP 均拒绝签发。
- 尚未验证递归数据范围、并发目录移动、多 APP 实库切换、管理员审计、完整 HTTP 流程及第三方存储。当前按层查询祖先，列表实现时需验证批量查询性能。

### 2026-12-21 · 三种视图与管理员审计

复用本地 PostgreSQL 和 Redis。[查询测试](../../pkg/module/drive/query_test.go)使用事务回滚，首次访问并发测试使用独立连接，结束后按随机测试用户清理根目录及授权。

- `go test ./pkg/module/drive -race -count=2 -shuffle=on` 两轮通过。六个并发请求得到同一个个人根目录和一份 Admin 授权。验证团队角色、部门重复授权及撤权，直接共享不返回上级信息，继承中断和数据范围在分页前生效。验证管理员查询、新建、更新和选择附件的审计记录，包括失败回滚后的日志。
- `go test -p 1 ./pkg/module/drive ./pkg/module/file ./pkg/module/setting ./pkg/module/authorize/auth -count=1` 四包通过。文档相对链接、章节锚点及 `git diff --check` 检查通过。
- 当前以现有授权关系作为测试前提。授权维护、并发移动、递归数据范围、多 APP 实库、非 PostgreSQL 数据库、HTTP 调用和大目录性能尚未验收。

### 2026-12-21 · 授权与撤权

- [授权集成测试](../../pkg/module/drive/grant_test.go)使用本地 PostgreSQL、Redis 和进程内 Gin。验证角色授权、替换、重复撤权、保留继承权限、拒绝非法权限位及非本 APP 用户，检查成功与失败审计。
- 通用 auth2role 五种写入、混合新增、integration 有序事务均返回 403，原授权保持不变。
- `go test -p 1 ./pkg/module/drive ./pkg/module/file ./pkg/module/setting ./pkg/module/authorize/auth -count=1` 中 File、Setting、Auth 通过。Drive 审计断言错误依赖记录顺序，改为核对完整状态集合后 `go test ./pkg/module/drive -race -count=2 -shuffle=on` 两轮通过。
- 尚未端到端验证角色和部门删除的级联清理、跨 APP 实库、用户和部门的正常授权及 Drive 专用 HTTP 路由。

### 2026-12-21 · 目录与授权 HTTP

- [路由测试](../../pkg/module/drive/routes_test.go)使用 http_tes、现有 PostgreSQL 和 Redis。固定测试身份验证六个 POST 接口、同名编号、版本冲突、字段白名单、批量移动成环回滚。临时普通用户使用短期登录令牌验证共享、撤权、越权拒绝与条件更新整批回滚。六个接口均拒绝匿名请求。
- `go test ./pkg/module/drive -race -count=2 -shuffle=on` 两轮通过。`go test -p 1 ./pkg/module/drive ./pkg/module/file ./pkg/module/setting ./pkg/module/authorize/auth -count=1` 四包通过。
- [前端指南](../../doc/modules/drive/examples.md)及 [Skill](../../skills/eta-drive/SKILL.md)覆盖当前六个路由。临时项目执行 `python3 skills/install.py both <临时目录> eta-drive`，两份文件均与源文件一致。相对链接与章节锚点检查通过。
- 尚未通过多 APP 实库验证隔离，未进行浏览器或 AI 工具端到端联调。上传、受控访问、复制和删除仍待接入。

### 2026-12-21 · 上传与受控访问

- [Drive 上传集成测试](../../pkg/module/file/drive_test.go)通过 http_tes 使用现有 PostgreSQL、Redis 和临时本地存储。覆盖普通上传、同名编号、有权秒传、缺少 Usage 时回退、直传资格隔离、乱序补片、任务归属、撤权后禁止续传和并发完成幂等。绑定回调失败时核对物理文件、上传记录和磁盘对象均未留下。
- 普通用户授权后可申请预览地址，撤销 Usage 后拒绝新申请，旧地址在有效期内仍可读。强制本地存储直连返回 400。第二个 PostgreSQL schema 验证内部函数无法签发另一个 APP 的 drive_id。
- `go test -p 1 ./pkg/module/drive ./pkg/module/file ./pkg/module/setting ./pkg/module/authorize/auth -count=1` 四包通过。首次竞态检测发现后台操作日志与配置注册并发读写 Setting 默认配置表，已统一加读写锁。修复后执行 `go test ./pkg/module/file -race -run 'TestDriveUploadHTTP|TestUploadBindingRollback' -count=2` 两轮通过。
- `./openapi/build.sh` 和 `./openapi/build.sh --check` 通过。对照实际注册核验六条新增路由。临时项目安装 eta-drive 和 eta-file 的 Codex、Claude Code 两套副本，文件内容、相对链接及章节锚点通过检查。
- 待验证完整跨 APP HTTP、合同业务入口、真实 OSS 与 MinIO、浏览器联调和管理员上传失败审计。预览当前仅签发地址，kkFileView 转换后续接入。

### 2026-12-21 · 文件复制、删除与模拟合同

- [复制](../../pkg/module/drive/copy_test.go)、[删除](../../pkg/module/drive/delete_test.go)和 [HTTP](../../pkg/module/drive/routes_test.go) 验证同名编号、目标权限继承、根目录保护、显式递归、子项拒绝整批回滚、版本冲突、清除直接授权和管理员审计。
- [模拟合同](../../pkg/module/file/contract_test.go)使用两名临时普通用户。合同授权及关联在测试内模拟，Drive HTTP、签发函数和代理取流使用实际实现。两种引用均验证预览和下载、反向撤权、伪造附件及拒绝时不签发。删除后原 drive_id 无法重新签发，之前签发的有效链接、独立副本及直接引用 file_id 的合同仍可读取。
- `go test -p 1 ./pkg/module/drive ./pkg/module/file ./pkg/module/setting ./pkg/module/authorize/auth -count=1` 四包通过。OpenAPI 构建及 --check 通过，共 29 项操作。未开发前端演示，未新增生产合同路由。跨 APP HTTP、外部存储及上传失败审计仍待验证。

### 2026-12-22 · Drive 文档与接口契约验收

- 对照 [File 样板](../../doc/modules/file/readme.md)维护[分步指南](../../doc/modules/drive/readme.md)、[15 项接口参考](../../doc/modules/drive/api.md)、[前端示例](../../doc/modules/drive/examples.md)和 [Go 集成](../../doc/modules/drive/development.md)。同步模块导航和 eta-drive Skill。
- 首轮回归中 TestSigningModes 仍断言 AWS 签名参数。按当前 OSS 原生 SDK 改为校验 x-oss-expires 和 x-oss-signature。重跑 `go test -p 1 ./pkg/module/drive ./pkg/module/file ./pkg/module/setting ./pkg/module/authorize/auth -count=1` 四包通过。
- `./openapi/build.sh` 和 `./openapi/build.sh --check` 均通过。核对 Drive 路由集合、文档与契约一致，31 个接口 JSON 样例通过 Schema 校验。curl 片段通过 bash -n。临时目录安装 Codex 和 Claude Code 版 Skill，检查相对链接和锚点。
- 11 个 JavaScript 片段语法检查通过，使用 Node 模拟请求验证普通上传、秒传及中断后仅补缺片。未进行真实浏览器端到端测试，未对公网运行写入类 curl。完整跨 APP HTTP 与异常注入仍待验证。

### 2026-12-22 · Drive 上传审计与跨 APP 隔离

- [HTTP 集成测试](../../pkg/module/file/drive_isolation_test.go)使用同一用户在两个 APP 的不同身份，验证请求头不能切换文件归属，检查目录查询、上传、访问、更新、删除、分片任务与管理员审计的隔离。
- 复现上传失败审计随事务回滚丢失。修复后，普通上传、秒传和分片合并在写入上传记录失败时均保留失败审计，无错误成功记录。分片任务可继续合并，重复完成不重复创建文件。
- `go test ./pkg/module/file -race -run 'TestDriveAppHTTP|TestDriveUploadInterruptedHTTP' -count=2` 连续两次通过。中断通过 HTTP 测试请求模拟，未进行浏览器断网实测。
- `go test -p 1 ./pkg/module/drive ./pkg/module/file ./pkg/module/setting ./pkg/module/authorize/auth -count=1` 四包通过。`./openapi/build.sh` 与 `./openapi/build.sh --check` 通过，覆盖 42 项操作和 68 份 Markdown。
