# 从新增到清理

[通用 API](readme.md) · [复杂查询](filters/examples.md)

各页使用相同字典背景。测试命名空间 doc_demo 中新增 note、memo 两项，同属 demo 类别。返回 ID 和更新时间仅为示例，必须换成实际结果。以下代码假定 api 已解包 result，在隔离测试应用中运行。

```js
const namespace = "doc_" + crypto.randomUUID()
const filters = [{ column: "namespace", operator: "=", value: namespace }]
const data = ["note","memo"].map((name, i) => ({
  namespace, name, code: String(i), category: "demo"
}))
const added = await api("/dict/create", { data })
const page = await api("/dict/query", {
  filters, auto_count: true, order_by: [{column:"id", asc:true}]
})
if (page.total !== 2) throw new Error("请复核命中范围")
const row = page.data[0]
const detail = await api("/dict/detail/" + encodeURIComponent(row.id), {})
const result = await api("/dict/update", {
  data: [{id: row.id, updated_at: row.updated_at, name: "edited"}]
})
if (result.data?.err_data?.length || result.rows_affected !== 1) {
  throw new Error("请刷新并核对版本")
}
```

分别请求 aggregate 和 partition，前者应有一个分组，后者应有两行。条件修改后重新获取版本，再按 ID 删除一行。最后仅清理本次生成的记录。

```js
const ids = added.data.map(x => x.id)
if (ids.length !== 2) throw new Error("缺少新增记录 ID")
const selected = [...filters, {column:"id", operator:"in", value:ids}]
const preview = await api("/dict/count", {filters:selected})
if (preview.total === 2 && confirm("清理本次新增的两条测试数据？")) {
  await api("/dict/delete_by_filters", {filters:selected})
}
```

上面清理代码接续第一个代码块。若已手动删除一条，应先重新核实剩余 ID 和数量。动态数据可复用相同操作结构，将前缀改为 /data/{code}，替换全部业务字段和条件。不要复制字典的命名空间字段到不含该列的模板。
