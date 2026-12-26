# 调用示例

使用已经登录的同源会话，base 为含代理前缀的 API 基址，authorization 从登录结果取得。部署启用传输加密时使用项目的协议客户端。

```js
async function sales(base, authorization, floor) {
  const response = await fetch(base + "/sql/query", {
    method: "POST",
    headers: { Authorization: authorization, "Content-Type": "application/json" },
    body: JSON.stringify({
      sql: "SELECT id, amount FROM d_sales WHERE amount >= :floor ORDER BY id",
      params: { floor }, page_size: 20, count: true
    })
  })
  if (response.status === 401) throw Error("请重新登录")
  if (response.status === 403) throw Error("请核对菜单和模板权限")
  if (!response.ok) throw Error("请核对参数、只读限制和执行状态")
  const { success, result: data } = await response.json()
  if (!success) throw Error("查询失败")
  return data.rows.map(row => data.columns.map((name,i) => [name,row[i]]))
}
```

空数组表示无匹配记录。调用 sales(base, authorization, 10) 后检查每行金额及升序 ID。已发布报表使用 [execute](api.md) 取代即时 SQL。

## 区域销售报表从草稿到下载

先在隔离 APP 中确认 d_sales 包含 region、amount、creator_id，且 sales_by_region 尚未使用。以下示例只统计当前登录人创建的销售，region 为空时汇总所有区域。创建和发布需取得授权。仅执行用户直接使用已发布的 code。

```js
function client(base, authorization) {
  return async (op, body = {}) => {
    const res = await fetch(base + "/sql/" + op, {
      method: "POST", redirect: "error",
      headers: {Authorization: authorization, "Content-Type":"application/json"},
      body: JSON.stringify(body)
    })
    if (!res.ok) throw Error(op + " HTTP " + res.status)
    if (op === "download") return res.blob()
    const data = await res.json()
    if (!data.success) throw Error(op + " 失败")
    return data.result
  }
}

async function createReport(call) {
  const draft = await call("save", {
    name: "我的区域销售额", code: "sales_by_region",
    sql: "SELECT region, sum(amount) AS revenue FROM d_sales WHERE creator_id=:ctx.user_id /* if region != null */ AND region=:region /* end */ GROUP BY region ORDER BY region"
  })
  const preview = await call("debug", {id:draft.id, params:{region:"华东"}, page_size:20})
  return {id:draft.id, preview}
}

async function reportPage(call, page_num = 1) {
  return call("execute", {code:"sales_by_region", params:{}, page_num, page_size:20, count:true})
}

async function downloadReport(call) {
  const {id} = await call("export", {code:"sales_by_region", params:{}})
  for (let i = 0; i < 45; i++) {
    const task = await call("progress", {id})
    if (task.status === "已完成") return call("download", {id})
    if (task.status === "失败") throw Error("导出失败")
    await new Promise(resolve => setTimeout(resolve, 1000))
  }
  throw Error("轮询超时，请保留任务 ID 继续查进度 " + id)
}
```

1. 在浏览器中用 `const call = client(base, authorization)` 创建客户端。调用 `await call("tables")` 核对字段，真实数据不得写入静态脚本。
2. 执行 `const {id, preview} = await createReport(call)`。核对 preview.columns 为 region、revenue，有数据时只出现华东。空集时先核对创建人和业务数据。
3. 核对无误且已授权后执行 `await call("publish", {id, note:"首次发布"})`。检查 version 为 1。超时通过 history 回查，避免重复发布。
4. 执行 `const page = await reportPage(call)`。按 columns 顺序渲染 rows。若 page.page_num * page.page_size 小于 page.total，传入下一页码。执行 `await downloadReport(call)` 取得 Blob，交给页面的文件保存逻辑，核对首行和数据行数。
5. 后续发布前保存原版本号。需要恢复且获准时，先用 `await call("history", {id})` 核对快照，再执行 `await call("rollback", {id, version:1, note:"恢复首次发布"})`。检查版本号递增并再次执行报表。草稿保持原状。

## 关联客户表

若两张模板分别有 customer_id 和 id，可在即时查询中使用以下语句。须同时具备两表权限。先用小页验证关联基数，客户 ID 不唯一时合计可能重复。

```sql
SELECT c.id, sum(s.amount) AS revenue
FROM d_sales AS s JOIN d_customer AS c ON c.id = s.customer_id
WHERE s.creator_id = :ctx.user_id
GROUP BY c.id ORDER BY c.id
```
