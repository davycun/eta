import test from "node:test"
import assert from "node:assert/strict"
import { readFile } from "node:fs/promises"

test("inspection guide reuses its template and refreshes edited records", async () => {
  const md = await readFile(new URL("../../doc/modules/template/examples.md", import.meta.url), "utf8")
  const source = Array.from(md.matchAll(/```js\n([\s\S]*?)\n```/g), m => m[1]).join("\n")
  const build = new Function("fetch", source + "\nreturn {etaClient,prepareInspection,inspectionPage,tryInspection}")
  let model, row, creates = 0, session = "admin"
  const {etaClient,prepareInspection,inspectionPage,tryInspection} = build(async (url, options) => {
    const body = JSON.parse(options.body)
    assert.equal(options.method, "POST")
    const path = url.replace(/^\/eta\//, "")
    assert.equal(options.headers.Authorization, session)
    const ok = result => Response.json({code:"200", success:true, result})
    switch (path) {
      case "template/query": return ok(model ? {total:1,data:[model]} : {data:[]})
      case "template/create":
        creates++
        model = body.data[0]
        model.id = "1001"
        model.table.table_name = "d_inspection"
        return ok({rows_affected:1})
      case "data/inspection/query": {
        const data = row && (!body.filters?.length || row.outcome === "issue") ? [row] : []
        return ok({total:data.length,data})
      }
      case "data/inspection/create":
        row = {...body.data[0],id:"2001",updated_at:1700000000000}
        return ok({rows_affected:1})
      case "data/inspection/detail/2001": return ok({data:[row]})
      case "data/inspection/update":
        assert.equal(body.data[0].updated_at, row.updated_at)
        row = {...row,...body.data[0],updated_at:row.updated_at+1}
        return ok({data:{success_data:[{id:row.id}]}})
      case "data/inspection/delete":
        assert.deepEqual(body.data, [{id:row.id,updated_at:row.updated_at}])
        row = undefined
        return ok({rows_affected:1})
      default: assert.fail(path)
    }
  })
  const admin = etaClient("/eta/", "admin")
  await assert.rejects(prepareInspection(admin))
  const expected = {template_id:"1001",code:"inspection"}
  assert.deepEqual(await prepareInspection(admin, true), expected)
  assert.deepEqual(await prepareInspection(admin, true), expected)
  assert.equal(creates, 1)
  session = "user"
  const saved = await tryInspection("/eta/", "user")
  assert.equal(saved.updated_at, 1700000000001)
  const page = inspectionPage(etaClient("/eta", "user"))
  await page.remove(saved)
  assert.equal((await page.list()).total, 0)
})
