# 组合事务

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

服务先解析 items 中的 entity_code，再按对应实体类型重新绑定 param.data。每项使用独立的服务方法。order 为 true 时按请求顺序调用，默认可并发。

## 一次读取两组选项

`POST /integration/transaction`

响应在 result.items，各项有 entity_code、command 和 result。静态实体使用注册名 eta_dict，动态实体使用模板 code。

```js
await api("/integration/transaction", {
  "order": true,
  "items": [
    {
      "entity_code": "eta_dict",
      "command": "query",
      "param": {
        "filters": [
          {
            "column": "category",
            "operator": "=",
            "value": "证件类型"
          }
        ]
      }
    },
    {
      "entity_code": "eta_dict",
      "command": "count",
      "param": {
        "filters": [
          {
            "column": "namespace",
            "operator": "=",
            "value": "demo"
          }
        ]
      }
    }
  ]
})
```

## 先写入再查询

`POST /integration/transaction`

先建立巡检模板。第二项使用已知的设备名，接口没有在此示例中把前一项生成的 ID 注入下一项。

```js
await api("/integration/transaction", {
  "order": true,
  "items": [
    {
      "entity_code": "inspection",
      "command": "create",
      "param": {
        "data": [
          {
            "device_name": "三号泵",
            "outcome": "ok"
          }
        ]
      }
    },
    {
      "entity_code": "inspection",
      "command": "query",
      "param": {
        "filters": [
          {
            "column": "device_name",
            "operator": "=",
            "value": "三号泵"
          }
        ]
      }
    }
  ]
})
```

## 联调要点

应用库和本地库分别处理提交与回滚，当前实现不保证跨库原子提交。支持 create、update、delete、update_by_filters、delete_by_filters、query、count、detail、partition。并发执行时不要依赖数组顺序。网络超时后先核对写入结果，避免重复提交。

## 源码入口

[integration/dto.go](../../../pkg/module/integration/dto.go) · [integration/controller.go](../../../pkg/module/integration/controller.go) · [integration/service.go](../../../pkg/module/integration/service.go)
