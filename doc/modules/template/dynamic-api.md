# 动态业务表调用

[模板](readme.md) · [完整巡检示例](../data/readme.md) · [通用操作索引](../../api/readme.md)

1. 通过 [query](../../api/query.md) 查询 /template，按 code 精确匹配，确认在当前 APP 中恰有一个可用模板。
2. 读取 table.fields，按业务列、[公共列](../../api/base-entity.md)和写入限制建立字段映射。权限和回调以目标部署为准。
3. 以 /data/{code} 替换通用接口前缀。下面的 api 返回已解包的 result。

```js
async function listRecords(api, code) {
  if (typeof code !== "string" || !code.trim()) throw new Error("缺少模板编码")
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

新增用 [create](../../api/create.md)，保存后用 [detail](../../api/detail.md) 回查，编辑用 [update](../../api/update.md)。[条件修改](../../api/update-by-filters.md)、[删除](../../api/delete.md)和[条件删除](../../api/delete-by-filters.md)先核对目标范围。统计选择 [count](../../api/count.md)、[分组](../../api/aggregate.md)或[窗口](../../api/partition.md)。静态契约不能推断当前 APP 的列定义。[导入](../../api/import.md)按当前模板校验表头，[导出](../../api/export.md)按当前 APP 和用户的可见范围取数。

## 条件写入与统计

上述 api 可由[前端请求层](examples.md#请求层)的 etaClient 构造，管理接口仅在初始化时使用。以下均为 POST 的请求体。先在独立测试表插入一号泵 ok 和二号泵 issue。

| 目标 | 路径 | 请求体 |
| --- | --- | --- |
| 查异常数量 | /data/inspection/count | `{"filters":[{"column":"outcome","operator":"=","value":"issue"}]}` |
| 分组汇总 | /data/inspection/aggregate | `{"group_columns":["outcome"],"aggregate_columns":[{"column":"id","agg_func":"count","alias":"items"}]}` |
| 保留明细并标注组内数量 | /data/inspection/partition | `{"columns":["id","outcome"],"partition_columns":[{"columns":["outcome"],"agg_column":"id","agg_func":"count","alias":"items"}]}` |

此时 total 为 1，分组返回两组，窗口查询返回两条带 items 的明细。窗口统计值按组重复，不能跨行求和。

**只在已确认目标的测试表中使用下列写操作。** 假设先按版本把二号泵改成 ok。用下列 filters 调 query 和 count，确认仅命中本轮一号泵记录后，向 POST /data/inspection/update_by_filters 发送以下请求。

```json
{"filters":[{"column":"device_name","operator":"=","value":"一号泵"}],"data":{"outcome":"issue"}}
```

期望 rows_affected 为 1，回查一号泵为 issue，二号泵仍是 ok。生产环境优先按 id 和 updated_at 编辑。设备名可能重复，预查无法防止并发新增。

清理单行用 [delete](../../api/delete.md)。确需批量清理时用已确认的测试记录 ID 集合，先查询并核对权限范围，再向 POST /data/inspection/delete_by_filters 提交，例如下方仅包含本轮一号泵的示意 ID。不能直接使用示意值或空条件。

```json
{"filters":[{"column":"id","operator":"in","value":["2002"]}]}
```

删除后重新查询并核对影响行数。批量操作失败时先回查，禁止自动重放。接口索引见 [API 参考](api.md)。
