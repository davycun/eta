---
name: eta-data
description: 在前端项目中实现已有动态模板的记录管理和 /data/:code CRUD。用于对接 Eta 后端的 /data/inspection/create、/data/inspection/query、/data/inspection/aggregate。
---

# 动态数据与巡检记录

先在前端项目根目录检索 `.eta/tables/*.json`，按业务用途匹配 definition.code，用这个编码查表。已登记表不可见时核对应用和权限，不要自动另建。读取模板字段后生成列表、详情和表单。使用真实 code 与业务字段，编辑保留版本。需要新建模板时首选 eta-template。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

用完整 code 构造路径，包括开头的 d 和下划线。device 与 d_device 可以同时存在。服务端先精确匹配 code，找不到才按实际表名匹配。不要依赖表名回退。旧版可能裁掉前导字符，未确认服务端修复时先核实该编码的路由目标。

## 先读取实际字段

```js
const schema = await api("/template/query", {
  filters: [{ column: "code", operator: "=", value: "inspection" }],
  columns: ["code", "status", "table"]
})
```

确认 data 中恰好有一条 ready 模板，按 table.fields 生成字段。单条详情用 POST /data/inspection/detail/:id，删除用 POST /data/inspection/delete，提交 data 数组，每项带最新 id 和 updated_at。



## 工作原理

请求路径中的 code 决定表结构。LoadTable 从当前应用加载模板、合并表设置，再把配置放进请求上下文供 Controller 绑定字段。下列示例依赖巡检模板，outcome 采用字典中的业务编码。

## 批量提交巡检结果

`POST /data/inspection/create`

客户端只将模板定义的业务字段和允许的公共字段放入 data。保存后重查，获取记录 id。

```js
await api("/data/inspection/create", {
  "data": [
    {
      "device_name": "一号泵",
      "outcome": "ok"
    },
    {
      "device_name": "二号泵",
      "outcome": "issue"
    }
  ]
})
```

## 筛选异常设备

`POST /data/inspection/query`

结果列表来自 result.data。若只有上一步的两条数据且均可见，本次查询应显示二号泵。

```js
await api("/data/inspection/query", {
  "columns": [
    "id",
    "device_name",
    "outcome",
    "updated_at"
  ],
  "filters": [
    {
      "column": "outcome",
      "operator": "=",
      "value": "issue"
    }
  ],
  "page_size": 20,
  "page_num": 1,
  "auto_count": true
})
```

## 按结果统计

`POST /data/inspection/aggregate`

按 outcome 分组，devices 表示每组记录数。同一台设备巡检多次会计入多条。

```js
await api("/data/inspection/aggregate", {
  "group_columns": [
    "outcome"
  ],
  "aggregate_columns": [
    {
      "column": "id",
      "agg_func": "count",
      "alias": "devices"
    }
  ]
})
```

## 更正记录

`POST /data/inspection/update`

row 来自异常列表。保存后重新加载列表与统计，确认记录已移出异常组。

```js
await api("/data/inspection/update", {
  data: [{ id: row.id, updated_at: row.updated_at, outcome: "ok" }]
})
```

## 联调要点

找不到模板时，依次检查应用、code 和模板定义。路径使用 inspection，物理表名 d_inspection 用于数据库配置，两者不能混用。
