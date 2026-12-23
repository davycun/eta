# 通用导入

- 编号：20261222-generic-import-a553da
- Issue：无
- 类型：feat
- 状态：review
- 负责人：davy
- 分支：feat/20261222-generic-import-a553da
- 基线分支：main
- 基线提交：a228881cd53544baf39ee7e5a60132b0c168abc7
- 模块：core
- 更新日期：2026-12-23

## 范围与协作

通用 POST /{base}/import 使用本人上传的 File ID，按路由实体或当前 APP 的动态模板确定目标。同步检查首表表头，预检计数后异步分批新增。使用既有 DataTask，未引入迁移或其他需求依赖。新增 POST /task/import/:id 仅查询当前 APP 本人任务。通用任务入口按维护者意见保留原有权限。同步 OpenAPI、使用说明和下游 Skill，构建时也刷新了基线中落后的模板权限参考页。

## 批量导入

- 请求 batch_size 优先，其次为实体 ServiceConfig.ImportBatchSize，默认 1000。接受 1 至 10000，按字段数预留 SQL 参数空间。单任务按原顺序读取，每批独立事务并保存进度。
- 逐行绑定和校验。只有目标 INSERT 的已识别数据错误且回滚成功才二分重试，重建实体避免重复处理已修改的值。不可重复 Hook 可通过 DisableImportRetry 停用拆批。权限、Hook、连接、事务结果异常中止，不重放。
- [x] PostgreSQL 按 xmin 验证 1001 行分两次提交，分别为 1000 和 1 行。三行默认一次提交，指定 batch_size 为 2 时两次提交。CHECK 约束拒绝第 4 行后两条有效记录各提交一次。已覆盖参数范围、配置优先级及禁用重试，未作耗时基准测试。

## 需求与验收

- [x] 错表返回 400，不创建任务。拒绝重复、未知、系统、空白及缺失必填列。可选列可省略。
- [x] 同一文件在字典和动态表分别按整数、字符串解析。字典跳过空白行，报告原始行号 4，继续写入后续有效记录。
- [x] 用户写入平台库，关联当前 APP。拒绝他人的文件及进度查询，静态和动态表均检查新增路径的管理权限。
- [x] 工作树隔离 PostgreSQL 和 Redis，先复现空响应，后执行以下验证。测试清理临时文件、字典、用户及关联、模板、动态表和任务。

```sh
go test -p 1 ./pkg/common/dorm/xa ./pkg/core/service ./pkg/core/controller ./pkg/module/menu/menu_srv ./pkg/module/file ./pkg/module/dict ./pkg/module/template/data -run 'Test(GenericImport|Import|DocumentedAPI|DocumentedTemplate|FileMigration|Upload$)' -count=1 -v
go test -p 1 ./pkg/module/file -run '^TestGenericImport$' -count=1
./openapi/build.sh
./openapi/build.sh --check
node --test skills/tests/*.test.mjs
```

目标测试通过，xa、controller 与 menu_srv 由 HTTP 用例覆盖。最后一次单跑包含新增路径受限检查。OpenAPI 校验 57 项操作和 74 个 Markdown 文件。临时目录安装两种客户端的 eta-task、eta-template、eta-api，Node 测试 10 项通过。

## 当前接续点

待评审，未合并。默认使用 JSON 列名，仅支持单目标库，按批提交，失败保留已提交记录。进程内执行，无重启续跑，异常后先回查。未验证完整仓库、其他数据库方言、真实事务提交故障、跨 APP 实例、远端存储、进程中断及大文件并发。限制与请求示例见[导入说明](../../../doc/api/import.md)。
