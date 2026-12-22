# 识别接口并核对字段

## 从入口追到响应

1. 从 [实体配置](../../../../pkg/eta/datin/entity_config.go)、[通用注册器](../../../../pkg/core/controller/registry.go) 和模块 InitModule 找到真实方法、BaseUrl、条件注册与最终 Handler。区分 DisableApi、方法筛选和自定义发布。
2. 查 Controller、请求 DTO、绑定及校验函数。区分 Header、Path、Query 和 Body，核实默认值、类型转换、字段白名单和批量形状。
3. 追踪 ServiceType、Hook、数据库操作、认证中间件与 AuthFilter。检查业务校验、数据过滤、事务、并发、幂等和外部副作用。文件授权另查[业务附件](../../eta-module-dev/references/authorization.md)。
4. 对照响应 DTO、错误转换和实际请求。核实 HTTP 状态、业务 code、success、result、空值和 omitempty。查单元、HTTP、权限测试及现有调用方。实现和文档冲突先查原因。

## 决定写在哪里

- 通用实体和动态表以 [API 总览](../../../../doc/api.md)、[操作索引](../../../../doc/api/readme.md) 为公共来源。模块 api.md 列实际前缀、实体字段、可用操作、额外权限、限制和差异。每项链接对应公共页。分页、排序、Filters 和响应包装沿用已有定义。
- 核对 query、detail/:id、count、aggregate、partition、create、update、update_by_filters、delete、delete_by_filters。单列 import、export 是否只是预留。方法筛选分支须查实际绑定。
- 模板管理与动态记录分别使用 /template、/data/{code}，例子用当前 APP 已核实的编码和字段，详见 [Template](../../../../doc/modules/template/api.md)。
- 同名专用处理器按 [A–J](api-template.md) 完整说明。没有公开路由则交代内部入口和可见性，避免虚构 URL。

## 字段和权限

JSON 名称按真实序列化结果填写，区分 Go、数据库和 API 字段。说明 string、integer、number、boolean、object、array、null 及元素类型，递归解释嵌套对象。时间列明格式、单位、时区和是否可空。枚举逐个解释含义。

分别核实读写、必填、默认、可空、可否过滤和排序、敏感性、关联及约束。说明认证、角色、APP、数据范围、管理员特例、他人记录和资源二次授权。不要把登录成功推断为有权读写记录。
