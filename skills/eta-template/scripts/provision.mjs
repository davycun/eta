import { readFile, mkdir, writeFile } from "node:fs/promises"
import { resolve } from "node:path"
import { pathToFileURL } from "node:url"
import { createHash } from "node:crypto"
import { ensureTemplate } from "../assets/eta-table.mjs"

const keyPattern = /^[a-z][a-z0-9_]*$/
const json = async path => JSON.parse(await readFile(path, "utf8"))

export async function provision(args, env = process.env, request = fetch, root = process.cwd()) {
  const [mode, arg, page = "1"] = args
  if (!["discover", "describe", "verify", "apply", "adopt"].includes(mode) ||
      !arg || args.length > (mode === "discover" ? 3 : 2)) {
    throw Error("Use discover NAMESPACE [PAGE], describe CODE, verify KEY, adopt PLAN.json or apply PLAN.json")
  }
  const {ETA_API_URL, ETA_USERNAME, ETA_PASSWORD, ETA_APP_ID} = env
  if (!ETA_API_URL || !ETA_USERNAME || !ETA_PASSWORD)
    throw Error("Set ETA_API_URL, ETA_USERNAME and ETA_PASSWORD in the local agent environment")
  const url = new URL(ETA_API_URL)
  if (url.username || url.password || url.search || url.hash ||
      !(url.protocol === "https:" || (url.protocol === "http:" &&
        ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname)))) {
    throw Error("Use HTTPS or loopback HTTP without embedded credentials, query or fragment")
  }
  const base = url.href.replace(/\/+$/, "")
  let token
  async function post(path, body) {
    const headers = {"Content-Type": "application/json"}
    if (token) headers.Authorization = token
    if (ETA_APP_ID) headers["X-App-Id"] = ETA_APP_ID
    const response = await request(base + path, {method: "POST", headers, body: JSON.stringify(body),
      signal: AbortSignal.timeout(20000), redirect: "error"})
    const data = await response.json().catch(() => null)
    if (!response.ok || data?.success !== true)
      throw Error(path + " failed (HTTP " + response.status + "). Check app, permissions and protocol.")
    return data.result
  }
  const session = await post("/oauth2/login", {username: ETA_USERNAME, password: ETA_PASSWORD,
    ...(ETA_APP_ID ? {app_id: ETA_APP_ID} : {})})
  token = session?.authorization
  const app = session?.data?.app?.id
  if (typeof token !== "string" || !token || typeof app !== "string" || !app ||
      (ETA_APP_ID && ETA_APP_ID !== app)) throw Error("Cannot verify login application")
  if (mode === "discover") {
    if (!/^[1-9]\d*$/.test(page)) throw Error("Expected a positive page number")
    const result = await post("/template/query", {
      columns:["namespace","code","title","status","type"], page_num:Number(page), page_size:50,
      auto_count:true, filters: arg === "*" ? [] : [{column:"namespace",operator:"=",value:arg}]
    })
    if (!Array.isArray(result?.data)) throw Error("Unexpected catalog response")
    return {app_id:app, page:Number(page), total:result.total, tables:result.data.map(
      ({namespace,code,title,status,type}) => ({namespace,code,title,status,type}))}
  }
  if (mode === "describe") {
    const result = await post("/template/query", {
      filters:[{column:"code",operator:"=",value:arg}], columns:["id","code","title","namespace","status","type","table"],
      page_num:1,page_size:2
    })
    if (!Array.isArray(result?.data)) throw Error("Unexpected template response")
    return result.data.map(({id,code,title,namespace,status,type,table}) => ({
      id,code,title,namespace,status,type,table_name:table?.table_name,indexes:table?.indexes,
      fields:table?.fields?.map(({name,title,type,comment,binding_tag}) => ({name,title,type,comment,binding_tag}))
    }))
  }
  const input = mode === "verify" ? null : await json(resolve(root, arg))
  const key = mode === "verify" ? arg : input.key
  if (typeof key !== "string" || !keyPattern.test(key)) throw Error("Invalid business key")
  const dir = resolve(root, ".eta", "tables")
  const path = resolve(dir, key + ".json")
  const saved = await json(path).catch(error => {
    if (error.code !== "ENOENT") throw error
    return undefined
  })
  const target = createHash("sha256").update(JSON.stringify([base,app])).digest("hex")
  if (saved !== undefined && (saved?.target !== target || saved?.key !== key))
    throw Error("Check registry key, API address and selected application")
  if (mode === "verify" && !saved) throw Error("No recorded business key")
  if (saved && input && input.definition?.code !== saved.definition.code)
    throw Error("Business key already mapped to another code")
  const {purpose,definition} = input ?? saved
  if (typeof purpose !== "string" || !purpose.trim()) throw Error("Supply a business purpose")
  if (!definition || Object.keys(definition).some(k => !["code","namespace","title","status","type","table"].includes(k)) ||
      Object.keys(definition.table ?? {}).some(k => !["fields","indexes"].includes(k)) ||
      !Array.isArray(definition.table?.fields) || definition.table.fields.some(field =>
        Object.keys(field).some(k => !["name","type","title","comment","binding_tag"].includes(k))))
    throw Error("Only basic template definitions are supported by this helper")
  if (mode === "apply" && !ETA_APP_ID) throw Error("Confirm the discovered app ID in ETA_APP_ID before applying")
  let created = false
  const api = async (route, body) => {
    if (route === "/template/create") created = true
    return post(route,body)
  }
  const found = await ensureTemplate(api, definition, {create: mode === "apply" && !saved})
  if (saved && saved.template_id && saved.template_id !== found.id)
    throw Error("Template identity changed. Review registry.")
  if (saved && input) await ensureTemplate(async () => ({data:[found]}), saved.definition)
  if (!saved) {
    await mkdir(dir,{recursive:true})
    const record = {key,purpose,target,template_id:found.id,definition}
    await writeFile(path,JSON.stringify(record,null,2)+"\n",{flag:"wx"})
  }
  const route = "/data/" + found.code + "/query"
  const sample = await post(route,{columns:["id","updated_at"],page_num:1,page_size:1})
  if (!Array.isArray(sample?.data)) throw Error("Template recorded but data query was inconclusive")
  return {key,code:found.code,created,registry:".eta/tables/"+key+".json",readable:true}
}

if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  provision(process.argv.slice(2)).then(value => console.log(JSON.stringify(value,null,2)))
    .catch(error => {
      console.error(error.message)
      process.exitCode = 1
    })
}
