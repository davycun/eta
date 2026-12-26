import test from "node:test"
import assert from "node:assert/strict"
import {ensureTemplate, tableClient} from "../eta-template/assets/eta-table.mjs"

const schema = { namespace: "demo", code: "repair", title: "工单", status: "ready",
  table: {fields: [{name: "subject", title: "标题", type: "string", comment: "工单标题"}]} }

test("read-only first, create once and query again before reuse", async () => {
  const data = []
  const api = async (path, body) => {
    if (path === "/template/query") {
      assert.equal(body.filters[0].value, "repair")
      return {data, total: data.length}
    }
    assert.equal(path, "/template/create")
    data.push(...body.data)
    return {rows_affected: 1}
  }
  await assert.rejects(ensureTemplate(api, schema), /missing/)
  assert.equal(data.length, 0)
  for (let n = 0; n < 2; n++)
    assert.deepEqual(await ensureTemplate(api, schema, {create: true}), schema)
  assert.equal(data.length, 1)
})

test("ambiguous, incompatible and inaccessible templates do not trigger writes", async () => {
  for (const result of [{}, {data: [schema, schema]}, {data: [{...schema, namespace: "other"}]},
      {data: [{...schema, table: {fields: []}}]}, {data: [{...schema, status: "disable"}]}]) {
    const paths = []
    await assert.rejects(ensureTemplate(async path => { paths.push(path); return result }, schema, {create: true}))
    assert.deepEqual(paths, ["/template/query"])
  }
})

test("query, create, detail, edit and delete preserve Eta wire format", async () => {
  const calls = []
  const client = tableClient((path, body) => calls.push([path, body]), schema)
  const version = {id: "9007199254740993", updated_at: 1729000000000}
  client.list()
  client.add({subject: "A"})
  client.detail(version.id)
  client.edit(version, {subject: "B"})
  client.remove({...version, subject: "B"})
  assert.deepEqual(calls.map(([path]) => path), ["query","create","detail/"+version.id,"update","delete"].map(x=>"/data/repair/"+x))
  assert.deepEqual(calls[0][1].columns, ["id","updated_at","subject"])
  assert.deepEqual(calls[1][1], {data: [{subject:"A"}]})
  assert.deepEqual(calls[3][1], {data: [{...version,subject:"B"}]})
  assert.deepEqual(calls[4][1], {data: [version]})
  assert.throws(() => client.edit(version,{id:"2"}))
  assert.throws(() => client.remove({id:"1"}))
  assert.equal(calls.length, 5)
})

test("template indexes must enforce the full business key", async () => {
  const def = structuredClone(schema)
  def.table.indexes = [{class:"UNIQUE",fields:["subject"]}]
  await assert.rejects(ensureTemplate(async () => ({data:[schema]}),def), /index missing/)
  assert.deepEqual(await ensureTemplate(async () => ({data:[def]}),def),def)
  def.table.indexes[0].fields = ["unknown"]
  await assert.rejects(ensureTemplate(async () => ({data:[]}),def,{create:true}), /Invalid unique/)
})

test("data clients keep similar template codes distinct", async () => {
  for (const code of ["evice", "device", "ddevice", "_inspection", "d_device", "d_d_device"]) {
    const def = {...schema, code}
    const remote = {...def, table: {...def.table, table_name: "d_" + code}}
    const api = async (path, body) => {
      if (path === "/template/query") {
        assert.equal(body.filters[0].value, code)
        return {data: [remote], total: 1}
      }
      return path
    }
    assert.equal((await ensureTemplate(api, def)).code, code)
    assert.equal(await tableClient(api, def).list(), "/data/" + code + "/query")
  }
})

test("invalid template identifiers never reach a data or create request", async () => {
  for (const code of ["", "../device", "d/device", "device?"]) {
    const def = {...schema, code}
    let calls = 0
    const api = () => { calls++ }
    await assert.rejects(ensureTemplate(api, def, {create:true}), /Expected/)
    assert.throws(() => tableClient(api, def), /Expected/)
    assert.equal(calls, 0)
  }
})

test("explicit public access is verified independently from field types", async () => {
  const open = {...schema, type:"public"}
  const lookup = async () => ({data:[open]})
  await assert.rejects(ensureTemplate(lookup,schema), /mismatch/)
  await assert.rejects(ensureTemplate(lookup,{...schema,type:"other"}), /access type/)
  assert.equal((await ensureTemplate(lookup,open)).type,"public")
})
