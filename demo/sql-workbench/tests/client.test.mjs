import test from "node:test";
import assert from "node:assert/strict";
import { client, quoted, tree } from "../client.mjs";
test("同源前缀和标识符", () => {
  for (const v of ["//elsewhere", "https://example.org", "/../other"])
    assert.throws(() => client(v, ""));
  assert.equal(quoted('a"b'), '"a""b"');
  assert.equal(
    tree([
      { name: "a", parent: "", id: "1" },
      { parent: "1", id: "2" },
    ])[1].depth,
    1,
  );
});
test("执行与拒绝响应", async (t) => {
  t.mock.method(globalThis, "fetch", async (url, o) => {
    assert.equal(url, "/eta/sql/execute");
    return Response.json(
      JSON.parse(o.body).code === "demo"
        ? { success: true, code: "200", result: { rows: [[1]] } }
        : { message: "拒绝" },
      { status: JSON.parse(o.body).code === "demo" ? 200 : 403 },
    );
  });
  const call = client("/eta", "");
  assert.deepEqual(await call("execute", { code: "demo" }), { rows: [[1]] });
  await assert.rejects(call("execute"), /拒绝/);
});
