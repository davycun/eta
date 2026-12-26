// api(path, body) sends authenticated POST JSON and returns the unwrapped result.
// Import this file or adapt it to the project's typed client. No I/O on import.
const reserved = new Set(("id eid created_at updated_at creator_id updater_id creator_dept_id " +
  "updater_dept_id field_updater field_updater_ids remark extra etl_extra ra_content meta_info deleted creator_name updater_name creator_dept_name updater_dept_name").split(" "))
const codePattern = /^[a-z_][a-z0-9_]*$/
const identifier = /^[a-z][a-z0-9_]*$/
const types = new Set("string text bool integer bigint numeric json array_int array_string time timestamp timestamp_tz file geometry".split(" "))

function checkDefinition(def) {
  if (def.type !== undefined && !["private","public"].includes(def.type)) throw new Error("Invalid template access type")
  if (typeof def.code !== "string" || !codePattern.test(def.code) || !def.namespace ||
      !def.title || def.status !== "ready" || !Array.isArray(def.table?.fields) ||
      !def.table.fields.length || def.table.table_name) throw new Error("Expected a ready template with default table naming")
  const names = new Set(reserved)
  for (const f of def.table.fields) {
    if (typeof f.name !== "string" || !identifier.test(f.name) || names.has(f.name) ||
        !types.has(f.type) || !f.title || !f.comment) throw new Error("Invalid or duplicate field: " + f.name)
    names.add(f.name)
  }
  const indexes = def.table.indexes ?? []
  if (!Array.isArray(indexes) || indexes.some(i =>
      i.class !== "UNIQUE" || Object.keys(i).some(k => !["fields","class"].includes(k)) ||
      !Array.isArray(i.fields) || !i.fields.length || new Set(i.fields).size !== i.fields.length ||
      i.fields.some(k => !names.has(k) || reserved.has(k)))) throw new Error("Invalid unique index")
}

export async function ensureTemplate(api, def, { create = false } = {}) {
  checkDefinition(def)
  const lookup = async () => {
    const result = await api("/template/query", {
      filters: [{ column: "code", operator: "=", value: def.code }],
      columns: ["id", "code", "namespace", "status", "type", "table"], page_num: 1, page_size: 2, auto_count: true
    })
    if (!Array.isArray(result?.data) || result.data.length > 1 ||
        (result.total != null && Number(result.total) !== result.data.length)) {
      throw new Error("Ambiguous template lookup")
    }
    return result.data[0]
  }
  let existing = await lookup()
  if (!existing && create) {
    await api("/template/create", { data: [def] })
    existing = await lookup()
  }
  if (!existing) throw new Error("Template missing or not visible")
  const fields = existing.table?.fields
  if (existing.code !== def.code || existing.namespace !== def.namespace ||
      existing.status !== "ready" || (existing.type || "private") !== (def.type ?? "private") || !Array.isArray(fields) ||
      (existing.table.table_name && existing.table.table_name !== "d_" + def.code) ||
      fields.length !== def.table.fields.length ||
      def.table.fields.some(f => !fields.some(g => g.name === f.name && g.type === f.type &&
        (g.binding_tag ?? "") === (f.binding_tag ?? "")))) {
    throw new Error("Template mismatch: review schema before writing")
  }
  for (const wanted of def.table.indexes ?? []) {
    if (!existing.table.indexes?.some(i => i.class === "UNIQUE" && !i.option &&
        JSON.stringify(i.fields) === JSON.stringify(wanted.fields)))
      throw new Error("Template mismatch: required unique index missing")
  }
  return existing
}

export function tableClient(api, def) {
  checkDefinition(def)
  const root = "/data/" + def.code
  const names = new Set(def.table.fields.map(f => f.name))
  function values(input) {
    if (!input || Array.isArray(input) || !Object.keys(input).length ||
        Object.keys(input).some(k => !names.has(k))) throw new Error("Expected business fields only")
    return input
  }
  function idOf(id) {
    if (typeof id !== "string" || !id.trim()) throw new Error("Expected a nonempty string ID")
    return id
  }
  function version(row) {
    if (!Number.isSafeInteger(row.updated_at) || row.updated_at <= 0) throw new Error("Refresh the record first")
    return { id: idOf(row.id), updated_at: row.updated_at }
  }
  return {
    list({ page_num = 1, page_size = 20, filters = [], order_by = [] } = {}) {
      return api(root + "/query", { columns: ["id", "updated_at", ...names],
        auto_count: true, page_num, page_size, filters, order_by })
    },
    detail(id) { return api(root + "/detail/" + encodeURIComponent(idOf(id)), {}) },
    add(input) { return api(root + "/create", { data: [values(input)] }) },
    edit(row, patch) { return api(root + "/update", { data: [{ ...version(row), ...values(patch) }] }) },
    remove(row) { return api(root + "/delete", { data: [version(row)] }) }
  }
}
