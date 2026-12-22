---
name: eta-architecture
description: 分析 Eta 的目录职责、启动装配、请求链路、动态表解析与下游扩展位置。用于理解项目或定位跨层问题。
---

# 定位 Eta 的实现

先确定调用者、应用、入口和预期结果。按问题选择一条链路，优先追踪真实注册代码，必要时再读[架构说明](../../../doc/architecture.md)。

## 启动与分层

- 从 [生命周期](../../../cmd/server/lifecycle_init.go) 核对启动顺序，追到 [模块初始化](../../../pkg/module/init.go) 和 [实体注册](../../../pkg/eta/datin/entity_config.go)。区分注册、迁移和实际发布。
- [common](../../../pkg/common) 提供基础能力，避免反向依赖业务模块。[core](../../../pkg/core) 负责通用机制，[eta](../../../pkg/eta) 负责装配，[module](../../../pkg/module) 实现具体业务。只为一个业务存在的判断留在模块内。
- 下游接入查[扩展指南](../../../doc/extension.md)，区分框架可复用入口和示例项目的配置。处理 [demo](../../../demo) 时先看目标项目的说明和测试方式。

## 从一个请求定位

1. 按 URL 搜索 BaseUrl 和独立 Gin 路由，对照[注册器](../../../pkg/core/controller/registry.go)确认实际方法，再追 Controller、DTO、ServiceType、Hook 和 SQL。
2. 核对 [认证](../../../pkg/eta/middleware/auth.go)、APP 库、[授权插件](../../../pkg/eta/plugin/plugin_auth/auth.go)、业务过滤及最终响应。检查缓存键与事务连接属于哪个 APP。
3. 动态请求从 [LoadTable](../../../pkg/eta/middleware/template.go) 追到 [模板解析](../../../pkg/module/template/cache.go) 和 Setting 合并。组合事务还要看 [parseTable](../../../pkg/module/integration/controller.go)。精确 code 优先，缺失才按实际表名匹配。
4. 选一个同类实例核对判断。普通 CRUD 看 [dict](../../../pkg/module/dict)，内部实体加专用接口看 [file](../../../pkg/module/file)。

说明结论时给出入口文件、关键调用、数据归属和可验证用例。明确区分源码观察、实际运行结果与设计建议。
