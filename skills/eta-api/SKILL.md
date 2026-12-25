---
name: eta-api
description: 为 Eta 标准 EntityConfig 实体或 /data/{code} 动态表实现查询、增删改、Filters、分组和窗口统计。适用于生成前端请求、核对参数、处理版本冲突与条件写入。
---

# Eta 通用接口

先读[操作索引](references/readme.md)，按任务只加载相应接口和[过滤规则](references/filters/readme.md)。

1. 确认 API 根地址、目标 APP、当前用户与实体前缀。用实际字段元数据和开放操作清单，动态表 code 从登记或模板查询获得。需要新表时使用 eta-template。Drive、File 等专用接口按各自契约处理。
2. 复用登录态和请求封装。POST JSON，Authorization 原样传递。把 ID 保存为字符串，不将开发账号密码写入前端。
3. 读取对应操作参考。详情取 data?.[0]，按行更新核对 err_data 与 rows_affected。移动端分页采用稳定排序。遇到缺失版本先重新查询。
4. 写入前确认业务授权与作用范围。校验所有条件，预览命中 ID，优先版本更新。禁止空条件重试或扩大授权范围。不要自动执行文档中的写入示例。
5. 验证成功、无数据、无权限、版本变化和零值提交，说明当前环境尚未验证的部分。[导入](references/import.md)按任务 ID 查询结果，[导出](references/export.md)仅在任务已完成后下载。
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

过滤器 支持 `=`、`!=`、`>`、`>=`、`<`、`<=`、`in`、`not in`、`like`、`is`、`is not`。嵌套 filters 表达一组条件。下例检索分类下名称包含“护照”或“身份证”的选项。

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

详见 参数绑定、修改参数、查询参数。
