# 运行和排查

- 修 Bug 时先补能复现问题的回归用例。
- 新增功能至少覆盖正常路径和相关异常路径。
- 根据风险补充并发、取消、幂等、兼容性和资源回收场景。
- 对改动的 Go 文件执行 `gofmt -w`。
- 先跑相关用例，再跑受影响的包与调用方。
- 使用 `-count=1` 确保实际执行。
- 并发逻辑可加 `-race`。
- 多个包共享同一测试库时可用 `-p 1` 避免同时迁移。
- 失败时区分代码、测试数据、配置和外部依赖问题，定位并修复后重跑。
- 检查目标用例确实执行，不能通过删除断言、跳过失败用例或只编译来宣称通过。
- 环境受限时完成可运行的测试，说明剩余阻塞与未验证范围。

从仓库根目录按影响选择命令。

```sh
go test ./pkg/common/storage -run '^TestStorageLocalStream$' -count=1
go test ./pkg/common/http_tes -run '^TestHealthDependencies$' -count=1
go test ./pkg/module/setting -run '^TestCRUD$' -count=1
```
