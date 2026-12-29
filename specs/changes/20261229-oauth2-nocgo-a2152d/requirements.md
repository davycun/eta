# 修复 OAuth2 无 CGO 构建

## FR-001 服务端支持关闭 CGO

下游项目关闭 CGO 时，Go 跳过导入 C 的 login_result.go，导致 service.go 调用 ProcessResult 时编译失败。与同包 service.go 一致，使用普通 Go 源文件，删除未使用的 C 导入。

验收时分别以 CGO_ENABLED=0 和 1 构建 ./cmd/server，两次都应成功。保留 customsql 的条件编译，关闭时不注册 SQL 路由。登录流程、APP 范围、权限和对外接口保持原样。

## 进度与证据

- 在 darwin/amd64 执行 `./cmd/server/build_test.sh`，修复前关闭 CGO 时在 service.go:37 报 undefined: ProcessResult。修复后两种设置都能从根目录构建并链接包含 cmd/server 的完整程序。脚本退出时清理临时产物。
- 两种模式下用 go list 核对，OAuth2 都包含 login_result.go。customsql 关闭 CGO 时使用 init_nocgo.go，开启时使用 init.go。
- `CGO_ENABLED=1 go test ./pkg/module/customsql -run '^(TestCompile|TestBind|TestParameterBoundaries)$' -count=1` 通过。
- 仅删除 C 导入，未改实体、迁移、CRUD、登录逻辑或路由。自定义 SQL 文档、OpenAPI 和对外 Skill 的 CGO 条件仍适用。未启动服务或执行登录、跨 APP 及数据库集成测试，未创建业务数据。

以上 SQL 路由行为对应本需求基线。后续 [PR #106](https://github.com/davycun/eta/pull/106) 单独引入 WASM 解析器，关闭 CGO 后也注册 SQL 路由。
