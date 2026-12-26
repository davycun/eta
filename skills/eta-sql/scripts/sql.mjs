import { writeFile } from "node:fs/promises";
import { pathToFileURL } from "node:url";
const ops =
  "tables query list detail save delete folder remove_folder publish rollback history debug execute logs export progress download".split(
    " ",
  );
export async function call(op, input, env = process.env) {
  if (!ops.includes(op) || !env.ETA_AUTHORIZATION)
    throw Error("检查操作和登录凭据");
  const base = new URL(env.ETA_API_URL);
  if (
    base.username ||
    base.password ||
    base.search ||
    base.hash ||
    !(
      base.protocol === "https:" ||
      (base.protocol === "http:" &&
        ["localhost", "127.0.0.1"].includes(base.hostname))
    )
  )
    throw Error("请使用 HTTPS 或本机 API");
  const r = await fetch(base.href.replace(/\/$/, "") + "/sql/" + op, {
    method: "POST",
    redirect: "error",
    headers: {
      Authorization: env.ETA_AUTHORIZATION,
      "Content-Type": "application/json",
    },
    body: JSON.stringify(input),
  });
  if (!r.ok) throw Error("SQL 请求失败 HTTP " + r.status);
  if (op === "download") return new Uint8Array(await r.arrayBuffer());
  const json = await r.json();
  if (!json.success) throw Error("请核对部署及登录状态");
  return json.result;
}
if (
  process.argv[1] &&
  import.meta.url === pathToFileURL(process.argv[1]).href
) {
  try {
    const op = process.argv[2];
    let raw = "";
    process.stdin.setEncoding("utf8");
    for await (const part of process.stdin) raw += part;
    const result = await call(op, JSON.parse(raw || "{}"));
    if (op === "download")
      await writeFile(process.argv[3], result, { flag: "wx", mode: 0o600 });
    else console.log(JSON.stringify(result));
  } catch (e) {
    console.error(
      e.message.startsWith("SQL 请求失败")
        ? e.message
        : "请核对请求、环境和输出文件",
    );
    process.exitCode = 1;
  }
}
