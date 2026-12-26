import { readFileSync, readdirSync } from "node:fs";
import { call } from "../eta-sql/scripts/sql.mjs";
import test from "node:test";
import assert from "node:assert/strict";
test("SQL 技能保留代理前缀并拒绝跨域跳转", async (t) => {
  const env = {
    ETA_AUTHORIZATION: "fixture",
    ETA_API_URL: "https://example.invalid/api",
  };
  t.mock.method(globalThis, "fetch", async (url, init) => {
    assert.equal(url, env.ETA_API_URL + "/sql/execute");
    assert.equal(init.redirect, "error");
    return Response.json({ success: true, code: "200", result: { rows: [] } });
  });
  assert.deepEqual(await call("execute", { code: "sales" }, env), { rows: [] });
  await assert.rejects(call("../other", {}, env));
});

test("SQL 离线调用参考覆盖全部 POST 操作并只引用包内页面", () => {
  const root = new URL("../eta-sql/", import.meta.url);
  const refs = readdirSync(new URL("references/", root));
  for (const name of ["api", "readme", "examples", "development"]) {
    assert.ok(refs.includes(name + ".md"));
  }
  for (const name of ["design", "database"]) {
    assert.ok(!refs.includes(name + ".md"));
  }
  for (const file of ["SKILL.md", ...refs.map((f) => "references/" + f)]) {
    const url = new URL(file, root);
    const body = readFileSync(url, "utf8");
    for (const [, href] of body.matchAll(/\]\(([^)#]+)\)/g)) {
      if (/^https?:/.test(href)) continue;
      const target = new URL(href, url);
      assert.ok(target.href.startsWith(root.href), href);
      assert.ok(readFileSync(target).length, href);
    }
  }
  const { paths } = JSON.parse(readFileSync(new URL("../../openapi/openapi.json", import.meta.url), "utf8"));
  const api = readFileSync(new URL("references/api.md", root), "utf8");
  const expected = Object.keys(paths).filter((p) => p.startsWith("/sql/") && paths[p].post);
  assert.ok(expected.length);
  const sections = api.split(/^## /m).filter((part) => part.includes("### A. 接口基本信息"));
  const documented = sections.map((section) => {
    const path = section.match(/^\| 请求路径 \| (\S+) \|$/m)[1];
    assert.ok(section.includes("| 请求方式 | POST |"));
    assert.ok(api.includes("[POST " + path + "](#" + section.split("\n")[0] + ")"));
    assert.equal([...section.matchAll(/^### ([A-J])\. /gm)].map((m) => m[1]).join(""), "ABCDEFGHIJ", path);
    const example = section.split("### E. Request Body")[1].split("### F. Response")[0];
    const body = JSON.parse(example.match(/\x60{3}json\n([^]*?)\x60{3}/)[1]);
    const schema = paths[path].post.requestBody.content["application/json"].schema;
    for (const key of Object.keys(schema.properties)) {
      assert.ok(example.includes("| " + key + " |"), path + " " + key);
    }
    const curl = section.split("### J. 调用示例")[1];
    assert.ok(curl.includes("$ETA_BASE_URL" + path + '"'));
    assert.deepEqual(JSON.parse(curl.match(/--data '([^']+)'/)[1]), body);
    return path;
  });
  assert.deepEqual(documented.sort(), expected.sort());
});
