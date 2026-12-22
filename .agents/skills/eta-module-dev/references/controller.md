# 选择 HTTP 入口

- 先查 [路由注册器](../../../../pkg/core/controller/registry.go) 和 [通用参数约定](../../../../doc/api.md)。
- 已有 query、create、update、update_by_filters 等能力时直接复用。
- 保持现有路径、请求字段、响应结构和错误语义兼容。
- 专用实体操作可用 `controller.Publish`。
- 独立路由在模块 InitModule 注册，并检查 [模块装配入口](../../../../pkg/module/init.go)。
- 同时检查单条、批量、条件更新和专用接口。
- 避免某条路径跳过字段白名单、权限、事务或并发控制。

[通用注册器](../../../../pkg/core/controller/registry.go) 在 DisableApi 为 true 时跳过注册。EnableMethod 或 DisableMethod 非空时逐项核实实际绑定的 Handler，特别检查受限方法分支。不能从存在路径推断能力已可用。通用 import 和 export 需确认是否有具体实现。

核对请求头、路径、查询、媒体类型、绑定和统一错误转换。明确哪些列允许写入，哪些来自服务端上下文。修改前检查下游调用方。通用行为附加规则看 [Hook](hook.md)，改写流程看[服务](service.md)。
