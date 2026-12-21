# 新增实体、服务和回调

[文档首页](readme.md) · [架构图](architecture.md) · [迁移](modules/migration/readme.md)

## 选择接入方式

| 需求 | 实现位置 |
| --- | --- |
| 表单随应用变化 | [模板](modules/template/examples.md) 和 [动态数据](modules/data/readme.md) |
| 固定字段、默认读写 | Go 实体与 EntityConfig |
| 在写入或查询前后增加处理 | hook.AddModifyCallback 或 hook.AddRetrieveCallback |
| 独立业务操作 | 自定义 Service 与 controller.Publish |
| 无实体的外部接口 | 模块 InitModule 中注册 Gin 路由，参考[名称解析](../pkg/module/namer/namer_srv/router.go) |

## 注册一个设备实体

按 [README 的设备示例](../readme.md#扩展开发) 创建 Device 并加入 entityConfig()。下表给出检查项。

| 配置 | 示例 | 影响 |
| --- | --- | --- |
| Namespace | demo | server.router_pkg 有限制时要包含这个命名空间 |
| Name | demo_device | 组合事务与注册表查找 |
| ControllerConfig.BaseUrl | /device | 生成 /device/query 等接口 |
| Table.EntityType | reflect.TypeOf(device.Device{}) | 绑定请求中的 data |
| Table.Located | entity.LocatedApp | 对目标应用执行迁移 |
| Migrate | true | 加入常规迁移清单 |

启动后验证 `POST /device/query`。如需要额外的列表接口，在设备模块的 InitModule 中注册下列逻辑。片段假设已导入 [controller](../pkg/core/controller)、[dto](../pkg/core/dto) 和 [iface](../pkg/core/iface)。

```go
controller.Publish("demo_device", "/recent", controller.ApiConfig{
    Handler: func(srv iface.Service, args any, rs any) error {
        param := args.(*dto.Param)
        param.PageNum = 1
        param.PageSize = 5
        return srv.Query(param, rs.(*dto.Result))
    },
})
```

该方法限定第一页五条记录，排序由客户端给出。如果最近更新是必须保证的业务约束，服务端也应固定排序方式。

```js
const recent = await api("/device/recent", {
  order_by: [{ column: "updated_at", asc: false }]
})
```

## 回调和服务如何配合

1. 参考[字典初始化](../pkg/module/dict/dict_srv/init.go)，以表名注册回调。在 [hook 辅助函数](../pkg/core/service/hook/func.go) 中选择 BeforeCreate、AfterUpdate 或 AfterDelete 等操作。
2. 更新回调可以对照旧值与新值，删除回调读取旧值。需要在原写入事务内操作时检查 [SrvConfig](../pkg/core/service/hook/config.go) 的数据库上下文。
3. 改变返回数组形状的回调应晚于逐条填充字段的回调。部门模块把 TreeResult 的 Order 设为 10000。
4. 新业务方法可嵌入 DefaultService 并注册 ServiceType，参考[字典服务](../pkg/module/dict/dict_srv/service.go)。独立请求体在 ApiConfig.GetParam 中返回对应指针。
5. 在 [InitModules](../pkg/module/init.go) 调用新模块的 InitModule。通用实体应在 InitData 阶段提前注册。

## 验收

使用测试应用分别检查有权限和无权限的请求、空结果、分页、无效字段、回调失败时的写入结果，以及重启后迁移能否重复执行。涉及外部系统的回调还要检查重复投递和异常恢复。
