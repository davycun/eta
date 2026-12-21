# 架构、启动与请求链路

[文档首页](readme.md) · [扩展指南](extension.md) · [数据库迁移](modules/migration/readme.md)

Eta 在一个 Go 进程内装配多个业务模块。Gin 负责 HTTP 请求，GORM 与数据库适配层处理持久化。Controller 和 Service 都有默认实现，模块可以替换具体服务或注册回调。实体配置把这些部分关联起来。

## 代码分层

| 层次 | 职责 | 从哪里开始读 |
| --- | --- | --- |
| 命令 | 用 Cobra 解析 server 命令并安排启动阶段 | [cmd/server](../cmd/server) |
| 基础设施 | 请求上下文、数据库方言、缓存、存储和监控 | [common](../pkg/common) |
| 通用业务流程 | 接口契约、参数绑定、服务工厂、SQL 构建、回调 | [core](../pkg/core) |
| 框架装配 | 注册实体、中间件、插件、路由和迁移器 | [eta](../pkg/eta) |
| 业务模块 | 实体字段、领域逻辑、专用接口 | [module](../pkg/module) |

## 启动顺序

[生命周期](../cmd/server/lifecycle.go) 按 Stage 编号排序执行。[阶段注册](../cmd/server/lifecycle_init.go) 决定每个阶段调用的函数。

1. 0–20 加载配置、安装全局插件、初始化应用资源。
2. 30–50 安装中间件、校验器，注册实体和默认配置。
3. 60 生成通用路由。70 执行各模块初始化，添加专用路由和回调。
4. 80–90 注册迁移回调并执行本地库迁移。最后启动监控和 HTTP 服务。

## 追踪一次字典查询

```mermaid
sequenceDiagram
    participant UI as 前端
    participant M as Gin 中间件
    participant C as Controller
    participant S as Service
    participant DB as 应用数据库
    UI->>M: POST /dict/query
    M->>M: 解析身份、应用与实体配置
    M->>C: 请求上下文
    C->>S: dto.Param
    S->>S: 授权过滤和查询前回调
    S->>DB: 查询数据及可选计数
    DB-->>S: 记录
    S->>S: 查询后回调
    S-->>C: dto.Result
    C-->>UI: 统一 JSON 响应
```

- [中间件](../pkg/eta/middleware/init.go) 按 Order 安装。普通实体从注册表解析。/data/:code 则由 [LoadTable](../pkg/eta/middleware/template.go) 读取当前应用模板，合并表配置。
- [服务工厂](../pkg/core/service/factory.go) 选择自定义服务或 DefaultService。字典服务嵌入默认服务，复用 [Retrieve](../pkg/core/service/service_retrieve.go)。
- [插件入口](../pkg/eta/plugin/init.go) 注册全局权限过滤、签名、几何处理、变更推送等逻辑。具体执行取决于操作、实体配置和外部服务。
- [字典模块](../pkg/module/dict/dict_srv/init.go) 额外注册查询与修改回调。with_tree 启用后，树回调在后面调整结果结构。

## 从接口反查实现

查 /dict/query 时先查 [实体清单](../pkg/eta/datin/entity_config.go) 的 BaseUrl，再查 [通用路由](../pkg/core/controller/registry.go)。查 /dict/list 时直接看字典模块的 controller.Publish。查 /oauth2/login 时从 [登录路由](../pkg/module/user/login/oauth2/init.go) 进入。这三类路径分别覆盖自动生成、实体扩展和手工注册。
