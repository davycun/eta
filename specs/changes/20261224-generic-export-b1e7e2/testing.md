# 测试与验收

使用 Go 1.27.4、独立配置的 PostgreSQL 和 Redis、本地私有存储。首次请求遇到本机 15432 端口拒绝连接，服务恢复后重跑。代码在基于 a80b27d 的隔离副本验证。测试用随机命名空间、动态表和测试用户，清理本轮数据和临时目录。

| 用例 | 需求与任务 | 实测 |
| --- | --- | --- |
| TC-001 | FR-001、003、005 / T002 | 非法分页、权限覆盖、路径、敏感列和无效过滤收到 400，未创建任务。未登录、跨用户和导入任务路径隔离通过。 |
| TC-002 | FR-002 / T003 | 字典过滤排序、空结果表头、动态表省略条件和空数组、保留 001、自定义 Query 返回脱敏值及批次参数独立通过。 |
| TC-003 | FR-003、006 / T004 | 2300 行分为 1000、1000、300，屏障强制第二批先完成。回读核对单表头、每行顺序、19 位编号、公式样式文本、空单元格。重复 ID、缺行、异常、进度失败、文件过大、合并缺文件均返回错误。 |
| TC-004 | FR-004～006 / T005 | HTTP 真实查询 2300 行回读逐行比较通过。故障驱动阻塞保存，确认 2/2 仍为合并中、下载 409，存储失败后保持不可下载。其他用户 404，修改结果记录的 APP 归属后拒绝下载，源数据变化 403，过期 410，清理后无本轮过期记录。 |
| TC-005 | FR-001～006 / T006 | 竞态检测复现 Query 中异步查询与主链路共写 err。分离工作协程错误并等待汇总后，核心与 HTTP 导出竞态测试均通过。 |
| TC-006 | FR-001～006 / T007、T008 | OpenAPI 构建及 --check 通过，63 个操作、74 份 Markdown。对外 Skill 双目录安装成功，Node 测试 10 项通过。 |

## 命令与回归结果

- `go test ./pkg/module/file ./pkg/module/dict ./pkg/module/template ./pkg/core/service ./pkg/core/controller -p 1 -count=1` 通过，包含导入回归。远程存储实测未启用。
- `go test -race ./pkg/core/service ./pkg/core/controller -count=1` 通过，controller 无独立测试。
- `go test ./pkg/module/file -race -run '^TestGenericExport' -count=1` 通过。
- `go test ./pkg/module/file ./pkg/core/... ./pkg/module/dict ./pkg/module/template -p 1 -count=1` 未全绿。基线单独运行 `go test ./pkg/core/builder ./pkg/core/service/hook -count=1` 复现 builder 六个旧 SQL 期望不一致和 hook.TestType 对未配置实体取表名的空指针。未修改上述测试。
- `./openapi/build.sh`、`./openapi/build.sh --check`、`node --test skills/tests/*.test.mjs` 通过。

## 未覆盖范围

未做十万行峰值压测、真实多实例宕机恢复、远程存储、其他数据库与 ES 实测。APP 不匹配使用结果记录模拟，未完整覆盖两个 APP 同编码动态表或真实菜单撤权。下载会重新查询，成本与数据量相关。临时工作目录在正常返回及捕获异常时回收，进程被强制终止时需依赖系统清理临时目录。

## 2026-12-25 原工作树复验

在 feat/20261224-generic-export-b1e7e2 比对隔离副本的全部 40 个变更文件，补齐数据库说明的行摘要表述后内容一致。随后更新复验记录和接续点。

- `go test ./pkg/module/file ./pkg/core/service ./pkg/core/controller -p 1 -race -run 'Test(Generic)?Export' -count=1` 通过，file 12.849 秒，service 6.096 秒。
- `go test ./pkg/module/file ./pkg/module/dict ./pkg/module/template ./pkg/core/service ./pkg/core/controller -p 1 -count=1` 通过，file 37.187 秒，dict 4.579 秒，template 1.432 秒，service 2.745 秒。controller 无独立测试。
- `./openapi/build.sh --check` 通过，验证 63 个操作及 74 份 Markdown。Node 10 项测试通过。变更 Go 文件 gofmt 检查无输出。
- 本次复验仅覆盖上述范围，前述 builder 与 hook 的基线失败仍保留。
