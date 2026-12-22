# Go 单元测试

在被测包附近的 `*_test.go` 编写表驱动子测试。测试公开入口可使用外部包，验证私有函数时留在包内。纯计算测试不需要导入 http_tes，导入会初始化服务。先检查同一测试包是否已有这种依赖。

- 缺陷用例要能区分修复前后的行为。参考[相似编码](../../../../pkg/module/template/cache_test.go)，分别测试精确匹配、禁用、回退、找不到和歧义。
- 文件用 `t.TempDir()`，外部 HTTP 依赖可用 `httptest.NewServer`，及时关闭响应流并登记清理。参考[驱动测试](../../../../pkg/common/storage/driver_test.go)。
- 优先断言业务值、错误类型和状态变化。对共享配置和全局注册项保存原值并在退出时恢复，不与会改同一状态的测试并行。
- 若结论依赖实际数据库方言、事务、权限或 Gin 绑定，再用 [http_tes](http-test.md) 验证。

从仓库根运行 `go test ./pkg/module/template -run '^TestResolveTemplate$' -count=1` 可查看表驱动用例的实际结果。
