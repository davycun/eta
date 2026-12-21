# 动态业务表调用

[模板](readme.md) · [完整巡检示例](../data/readme.md) · [通用操作索引](../../api/readme.md)

1. 通过 [query](../../api/query.md) 查询 /template，按 code 精确匹配，确认在当前 APP 中恰有一个可用模板。
2. 读取 table.fields，按业务列、[公共列](../../api/base-entity.md)和写入限制建立字段映射。权限和回调以目标部署为准。
3. 以 /data/{code} 替换通用接口前缀。下面的 api 返回已解包的 result。

```js
async function listRecords(code) {
  const meta = await api("/template/query", {
    filters: [{column:"code",operator:"=",value:code}],
    columns:["id","code","status","table"], auto_count:true
  })
  const model = meta.data?.[0]
  if (meta.total !== 1 || model?.status !== "ready" || model.code !== code)
    throw new Error("请核对 APP 和模板")
  const base = "/data/" + encodeURIComponent(model.code)
  return api(base + "/query", {columns:["id","updated_at"], page_size:20})
}
```

新增用 [create](../../api/create.md)，保存后用 [detail](../../api/detail.md) 回查，编辑用 [update](../../api/update.md)。[条件修改](../../api/update-by-filters.md)、[删除](../../api/delete.md)和[条件删除](../../api/delete-by-filters.md)先核对目标范围。统计选择 [count](../../api/count.md)、[分组](../../api/aggregate.md)或[窗口](../../api/partition.md)。静态契约不能推断当前 APP 的列定义。默认导入导出仍为预留。
