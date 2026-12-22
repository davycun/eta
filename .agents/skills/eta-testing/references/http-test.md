# 使用 http_tes 做集成测试

1. 优先使用仓库的 `.local/config_local.yml` 和维护者已通过 `.local/docker-compose.yml` 启动的 PostgreSQL、Redis。直接运行相关测试，不重复创建实例，不停止或重置已有服务。新环境按 [README](../../../../readme.md#快速开始) 准备。

   导入该包即会在 [init](../../../../pkg/common/http_tes/before.go) 中 [加载配置](../../../../pkg/common/http_tes/config.go)、注册路由并执行迁移。测试通过 httptest 请求进程内 Gin，无需单独启动 Eta。即使 `-run` 只匹配某个函数，同一测试二进制的包初始化仍会执行。

2. 用 [http_tes.Call](../../../../pkg/common/http_tes/http.go) 传入一个或多个 `HttpCase`。指定 Method、Path、Headers、Body 和 HttpCode。默认方法 POST、默认 HTTP 状态 200。

   通用操作可复用 [Create](../../../../pkg/common/http_tes/create.go)、[Query、Modify、Integration](../../../../pkg/common/http_tes/query.go)，先核对请求方法和返回结构。

3. 通过 `ResponseDest` 传入完整响应结构体的指针，或用 `ValidateFunc` 断言。

   Call 会校验 HTTP 状态，业务结果还需显式检查 success、code、关键字段、受影响行数和最终数据状态。

   仅填写 HttpCase.Code、Message 或打印响应无法完成这些断言。

4. Call 默认补充 Authorization。测试无登录请求时使用 `PerformRequest` 并省略凭据。

   测试不同权限时显式传各自的测试身份，避免在并行用例中修改全局 LoginToken。二进制响应、HEAD 和响应头可直接检查返回的 Recorder。

5. 写入用例使用独立数据、唯一名称和 `t.Cleanup`。创建成功后立刻登记清理，仅清理本用例的数据。

   分别验证成功、拒绝、参数边界、重复请求和失败后的数据状态。涉及权限时覆盖不同角色与 APP。避免在日志中打印敏感响应。

下面用健康检查演示原始响应断言。

```go
func TestHealth(t *testing.T) {
    w := http_tes.PerformRequest(http.MethodGet, "/health", nil, nil)
    require.Equal(t, http.StatusOK, w.Code)

    var result struct {
        Message string `json:"message"`
    }

    require.NoError(t, json.Unmarshal(w.Body.Bytes(), &result))
    require.Equal(t, "ok", result.Message)
}
```

该例放在导入 `http_tes` 的外部测试包中。

参考 [健康检查](../../../../pkg/common/http_tes/health_test.go)、[配置 CRUD](../../../../pkg/module/setting/http_test.go)和[动态模板](../../../../pkg/module/template/data/documented_test.go)。
