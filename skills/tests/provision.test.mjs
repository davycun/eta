import test from "node:test"
import assert from "node:assert/strict"
import { mkdtemp, readFile, writeFile, rm } from "node:fs/promises"
import { tmpdir } from "node:os"
import { join } from "node:path"
import { provision } from "../eta-template/scripts/provision.mjs"

const plan = {key:"repairs",purpose:"工单与统计",definition:{
  namespace:"workshop",code:"repair_order",title:"工单",status:"ready",
  table:{fields:[{name:"subject",title:"标题",type:"string",comment:"工单标题"}]}
}}
async function fixture(t) {
  const dir = await mkdtemp(join(tmpdir(),"eta-test-"))
  t.after(() => rm(dir,{recursive:true,force:true}))
  await writeFile(join(dir,"plan.json"),JSON.stringify(plan))
  const env = {ETA_API_URL:"https://eta.example/api/",ETA_USERNAME:"test-user",ETA_PASSWORD:"dummy-password",ETA_APP_ID:"42"}
  const tables = [], paths = []
  const reply = result => Response.json({success:true,result})
  async function mock(url,options) {
    const path = url.slice("https://eta.example/api".length)
    paths.push(path)
    const body = JSON.parse(options.body)
    if (path === "/oauth2/login") {
      assert.equal(body.password,"dummy-password")
      assert.equal(body.username,"test-user")
      return reply({authorization:"session-value",data:{app:{id:"42"}}})
    }
    assert.equal(options.headers.Authorization,"session-value")
    if (path === "/template/query") { assert.ok(body.columns.includes("type")); return reply({data:tables,total:tables.length}) }
    if (path === "/template/create") {
      tables.push({...body.data[0],id:"123"})
      return reply({rows_affected:1})
    }
    assert.equal(path,"/data/repair_order/query")
    return reply({data:[]})
  }
  return {tables,paths,env,run:(...args)=>provision(args,env,mock,dir),
    record:()=>readFile(join(dir,".eta/tables/repairs.json"),"utf8")}
}

test("discover, provision once and reuse the registered code in a new invocation",async t=>{
  const f = await fixture(t)
  assert.equal((await f.run("discover","*")).app_id,"42")
  assert.equal((await f.run("apply","plan.json")).created,true)
  const raw = await f.record()
  assert.equal(JSON.parse(raw).definition.code,"repair_order")
  assert.doesNotMatch(raw,/test-user|dummy-password|session-value|eta\.example/)
  assert.equal((await f.run("verify","repairs")).code,"repair_order")
  assert.equal((await f.run("apply","plan.json")).created,false)
  assert.equal(f.paths.filter(x=>x==="/template/create").length,1)
  f.tables.length = 0
  await assert.rejects(f.run("apply","plan.json"),/missing/)
  assert.equal(f.tables.length,0)
})

test("adopt existing table without remote writes",async t=>{
  const f = await fixture(t)
  await assert.rejects(f.run("adopt","plan.json"),/missing/)
  f.tables.push({...plan.definition,id:"123"})
  assert.equal((await f.run("describe","repair_order"))[0].fields[0].name,"subject")
  await f.run("adopt","plan.json")
  assert.equal(JSON.parse(await f.record()).template_id,"123")
  assert.ok(!f.paths.includes("/template/create"))
})

test("wrong application, missing password or unconfirmed target cannot create",async t=>{
  const f = await fixture(t)
  f.env.ETA_APP_ID="99"
  await assert.rejects(f.run("apply","plan.json"),/application/)
  delete f.env.ETA_APP_ID
  await assert.rejects(f.run("apply","plan.json"),/ETA_APP_ID/)
  delete f.env.ETA_PASSWORD
  await assert.rejects(f.run("apply","plan.json"),/ETA_PASSWORD/)
  assert.deepEqual(f.paths,["/oauth2/login","/oauth2/login"])
})

test("catalog and describe include access type and reject accidental adoption",async t=>{
  const f = await fixture(t)
  f.tables.push({...plan.definition,id:"135",type:"public"})
  assert.equal((await f.run("discover","*")).tables[0].type,"public")
  assert.equal((await f.run("describe","repair_order"))[0].type,"public")
  await assert.rejects(f.run("adopt","plan.json"),/mismatch/)
  assert.ok(!f.paths.includes("/template/create"))
})
