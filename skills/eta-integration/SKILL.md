---
name: eta-integration
description: 在前端项目中实现组合事务与多实体操作编排。用于对接 Eta 后端的 /integration/transaction。
---

# 组合事务

把每项写成 command、entity_code、param，检查顺序依赖。跨库写入单独考虑部分失败，超时后先对账。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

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
