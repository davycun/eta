# 从巡检表到前端页面

[建表步骤](readme.md) · [API 参考](api.md) · [条件与统计](dynamic-api.md) · [服务端接入](development.md)

以下 JavaScript 按顺序放入同一个浏览器 ES 模块，依赖 fetch。基址可用带代理路径的 URL，authorization 来自当前用户登录结果。建表初始化和业务页面分开运行。示例不自动登录、建表或删除记录。

## 请求层

```js
function etaClient(baseURL, authorization) {
  if (!baseURL || !authorization) throw new Error("请先选择应用并登录")
  const base = baseURL.replace(/\/+$/, "")
  return async (path, body = {}) => {
    const r = await fetch(base + path, {
      method: "POST", redirect: "error",
      headers: {"Content-Type":"application/json", Authorization:authorization},
      body: JSON.stringify(body)
    })
    const envelope = await r.json().catch(() => null)
    if (r.status === 401) throw new Error("请重新登录")
    if (r.status === 403) throw new Error("请核对应用和权限")
    if (!r.ok || envelope?.success !== true || envelope.code === "404" || !envelope.result)
      throw new Error("请求未确认，写入请先回查，HTTP " + r.status)
    return envelope.result
  }
}
```

## 查询是否已有巡检模板

本例使用开发初始化账号，变量名 adminAuthorization 仅表示示例用途。允许成员自助建表的应用应使用当前成员自己的登录凭据。已经通过 Skill 初始化的项目可直接跳到业务页面。创建超时后重新以默认只读方式调用，已有同名表时检查业务含义和附加约束。

```js
const inspection = {
  namespace:"demo", code:"inspection", title:"设备巡检", status:"ready",
  table:{fields:[
    {name:"device_name",title:"设备名称",type:"string",comment:"设备显示名称",binding_tag:"required"},
    {name:"outcome",title:"巡检结果",type:"string",comment:"巡检结果编码"}
  ]}
}

async function prepareInspection(api, allowCreate = false) {
  const find = async () => {
    const r = await api("/template/query", {
      filters:[{column:"code",operator:"=",value:inspection.code}],
      columns:["id","namespace","code","title","status","table"],
      page_num:1, page_size:2, auto_count:true
    })
    if (!Array.isArray(r.data) || r.data.length > 1 || (r.total ?? 0) !== r.data.length)
      throw new Error("请核实模板查询范围")
    return r.data[0]
  }
  let model = await find()
  if (!model && allowCreate) {
    const result = await api("/template/create", {data:[inspection]})
    if (result.rows_affected !== 1) throw new Error("建表结果不明，请回查")
    model = await find()
  }
  const fields = model?.table?.fields
  if (!model?.id || model.code !== inspection.code || model.namespace !== inspection.namespace ||
      model.status !== "ready" || model.table?.table_name !== "d_inspection" ||
      !Array.isArray(fields) || fields.length !== inspection.table.fields.length ||
      model.table.indexes?.length || inspection.table.fields.some(f => !fields.some(g =>
        g.name === f.name && g.type === f.type && (g.binding_tag ?? "") === (f.binding_tag ?? ""))))
    throw new Error("缺表、状态异常或结构不同，请核对后再使用")
  const probe = await api("/data/" + model.code + "/query", {columns:["id"],page_size:1})
  if (!Array.isArray(probe.data)) throw new Error("未确认读取权限")
  return {template_id:model.id, code:model.code}
}
```

## 创建两字段表单

先运行 `await prepareInspection(etaClient(baseURL, adminAuthorization))`。只有按[指南](readme.md#查找巡检表)确认缺表并获准创建后，才传第二个参数 true。再次以默认参数执行应返回相同模板 ID。用[登记流程](readme.md#登记与复用)保留映射。不要将本段管理逻辑放入普通用户的启动代码。

## 找到可用表单

管理端选择器可用以下函数分页展示已就绪模板。使用返回的 code 核实定义后再打开对应页面。仅按 title 或 alias 匹配可能选错表。

```js
function readyForms(api, page_num = 1) {
  return api("/template/query", {
    filters:[{column:"namespace",operator:"=",value:"demo"},{column:"status",operator:"=",value:"ready"}],
    columns:["id","code","title","alias"], page_num, page_size:20, auto_count:true,
    order_by:[{column:"id",asc:true}]
  })
}
```

## 业务页面

下面只使用普通用户会话。将已登记的 inspection 作为页面常量。输入控件只允许提交设备名和结果，版本冲突时保留草稿并重新读取。

```js
function inspectionPage(api) {
  const post = (action, body) => api("/data/inspection/" + action, body)
  const columns = ["id","updated_at","device_name","outcome"]
  function version(row) {
    if (typeof row?.id !== "string" || !row.id || !Number.isSafeInteger(row.updated_at) || row.updated_at <= 0)
      throw new Error("请先刷新记录")
    return {id:row.id, updated_at:row.updated_at}
  }
  async function detail(id) {
    if (typeof id !== "string" || !id) throw new Error("缺少记录 ID")
    const row = (await post("detail/" + encodeURIComponent(id), {columns})).data?.[0]
    if (row?.id !== id) throw new Error("记录不存在或不可见")
    version(row)
    return row
  }
  return {
    detail,
    async list(onlyIssues = false, page_num = 1) {
      const filters = onlyIssues ? [{column:"outcome",operator:"=",value:"issue"}] : []
      const r = await post("query", {columns,filters,page_num,page_size:20,auto_count:true,
        order_by:[{column:"id",asc:false}]})
      return {rows:r.data ?? [], total:r.total ?? 0}
    },
    async add(device_name, outcome) {
      if (!device_name?.trim() || !["ok","issue"].includes(outcome)) throw new Error("请检查设备和结果")
      const r = await post("create", {data:[{device_name:device_name.trim(),outcome}]})
      if (r.rows_affected !== 1) throw new Error("新增结果不明，请刷新核对")
    },
    async resolve(row) {
      const r = await post("update", {data:[{...version(row),outcome:"ok"}]})
      if (r.data?.err_data?.length || !r.data?.success_data?.some(x => x.id === row.id))
        throw new Error("保存未确认，请刷新并比较草稿")
      return detail(row.id)
    },
    async remove(row) {
      const r = await post("delete", {data:[version(row)]})
      if (r.rows_affected !== 1) throw new Error("删除未确认，请刷新列表")
    }
  }
}
```

## 联调要点

以下演示只在空测试表中手动运行一次。已有数据时通过用户选中的 ID 打开详情，不要按设备名自动修改历史记录。

```js
async function tryInspection(baseURL, authorization) {
  const page = inspectionPage(etaClient(baseURL, authorization))
  if ((await page.list()).total !== 0) throw new Error("请换用空测试表")
  await page.add("二号泵", "issue")
  const {rows,total} = await page.list(true)
  if (total !== 1 || rows[0]?.device_name !== "二号泵") throw new Error("请核对新增结果")
  const chosen = await page.detail(rows[0].id)
  const saved = await page.resolve(chosen)
  if (saved.outcome !== "ok" || (await page.list(true)).total !== 0) throw new Error("请刷新核对")
  return saved
}
```

运行 `const saved = await tryInspection(baseURL, authorization)`。成功后记录保留，异常列表为空。只有确认删除该测试记录时才调用 `await inspectionPage(etaClient(baseURL, authorization)).remove(saved)`。实际 UI 中保存期间禁用按钮，在 finally 恢复。切换用户或 APP 后丢弃旧列表、版本和请求客户端。
