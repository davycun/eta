# 实体增删改查与统计

[文档首页](readme.md) · [请求函数](client.md) · [模板接口](modules/template/api.md) · [动态数据](modules/data/readme.md)

[分操作完整参考](api/readme.md) · [Filters 专项](api/filters/readme.md) · [错误处理](api/error.md)

## 路由规则

[路由注册器](../pkg/core/controller/registry.go) 使用实体的 BaseUrl 生成下表中的 POST 路由。用户、字典等模块额外提供 /list，普通实体可直接从 /query 开始。以下写入示例仅用于独立测试应用。

| 后缀 | 请求体约定 |
| --- | --- |
| /query、/count | 查询参数。count 只计算数量 |
| /detail/:id | ID 放路径，body 仍可指定 columns |
| /create | data 是数组，单条也包数组 |
| /update、/delete | data 是数组，每项带 id 与查询返回的 updated_at |
| /update_by_filters | filters 指定范围，data 是单个对象 |
| /delete_by_filters | filters 指定范围 |
| /aggregate、/partition | 分组统计与窗口计算，见[统计查询](stats.md) |
| /import | [异步新增与失败行查询](api/import.md) |
| [/export](api/export.md) | 按查询条件异步生成 XLSX |

## 分页与复合过滤

```js
const page = await api("/dict/query", {
  columns: ["id", "updated_at", "name", "category"],
  filters: [
    { column: "namespace", operator: "=", value: "eta" },
    { column: "category", operator: "in", value: ["证件类型", "性别"] }
  ],
  order_by: [{ column: "id", asc: true }],
  page_num: 1, page_size: 20, auto_count: true
})
const rows = page.data ?? []
```

page_num 从 1 开始，默认页长 10。更改条件时回到第一页。columns 选择列，exclude_columns 排除列，实体可补充必要字段。extra 用于模块专用选项。

[过滤器](../pkg/common/dorm/filter/filter.go) 支持 `=`、`!=`、`>`、`>=`、`<`、`<=`、`in`、`not in`、`like`、`is`、`is not`。嵌套 filters 表达一组条件。下例检索分类下名称包含“护照”或“身份证”的选项。

```js
const result = await api("/dict/query", {
  filters: [
    { column: "category", operator: "=", value: "证件类型" },
    { filters: [
      { column: "name", operator: "like", value: "%护照%" },
      { logical_operator: "or", column: "name", operator: "like", value: "%身份证%" }
    ] }
  ]
})
```

## 创建、查询与详情

```js
await api("/dict/create", {
  data: [{ namespace: "demo", category: "联调", code: "test_only", name: "待核对" }]
})
const filters = [
  { column: "namespace", operator: "=", value: "demo" },
  { column: "code", operator: "=", value: "test_only" }
]
const page = await api("/dict/query", { filters, auto_count: true })
if (page.total !== 1) throw new Error("需要唯一测试记录")
const row = page.data[0]
const detail = await api("/dict/detail/" + encodeURIComponent(row.id), {
  columns: ["id", "updated_at", "name", "code"]
})
```

## 更新与删除

下例沿用上一节的 row 和 filters。updated_at 使用查询获得的毫秒时间戳。更新后重新读取记录，避免使用过期版本。

```js
await api("/dict/update", {
  data: [{ id: row.id, updated_at: row.updated_at, name: "已核对" }]
})
const latest = await api("/dict/query", { filters, auto_count: true })
const saved = latest.data?.[0]
if (latest.total === 1 && saved?.id === row.id && confirm("删除本次联调记录？")) {
  await api("/dict/delete", {
    data: [{ id: saved.id, updated_at: saved.updated_at }]
  })
}
```

### 条件写入

先用同一份条件计数。这里以当前用户明确选中的测试记录为范围，ids 来自表格勾选项。匹配数量不符时应重新加载列表。

```js
if (!ids.length) throw new Error("请先选择记录")
const filters = [
  { column: "id", operator: "in", value: ids },
  { column: "namespace", operator: "=", value: "demo" }
]
const preview = await api("/dict/count", { filters })
if (preview.total === ids.length && confirm("更新所选测试记录？")) {
  await api("/dict/update_by_filters", { filters, data: { remark: "已复核" } })
}
```

/delete_by_filters 影响全部匹配项，提交前应预览记录并确认范围。数量检查与修改是两次独立操作，之间的数据仍可能发生变化。

详见 [参数绑定](../pkg/core/controller/controller.go)、[修改参数](../pkg/core/dto/modify.go)、[查询参数](../pkg/core/dto/retrieve.go)。
