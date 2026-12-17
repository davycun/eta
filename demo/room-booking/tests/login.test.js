import { test } from "node:test";
import assert from "node:assert/strict";
import { resolveConfig } from "../public/configuration.js";
import { createClient } from "../public/eta.js";

const origin = "https://room.example.org:4433";
test("config defaults to the origin, independent of static mount", () => {
  for (const c of [undefined, {}, { baseurl: "", basepath: "/" }])
    assert.deepEqual(resolveConfig(c, origin), { base: origin, appId: "" });
  assert.equal(
    resolveConfig({ basepath: "eta/dev/" }, origin).base,
    origin + "/eta/dev",
  );
  assert.equal(
    resolveConfig({ baseurl: "https://api.example.org/" }, origin).base,
    "https://api.example.org",
  );
  assert.throws(() =>
    resolveConfig({ baseurl: "https://user:pass@api.example.org" }, origin),
  );
  assert.throws(() =>
    resolveConfig({ baseurl: "http://api.example.org" }, origin),
  );
});
test("direct Eta login, data and logout use the configured API prefix", async () => {
  const urls = [];
  const config = resolveConfig(
    {
      baseurl: "https://api.example.org",
      basepath: "/test/eta/",
      appId: "demo",
    },
    origin,
  );
  const client = createClient(config, async (url, options) => {
    urls.push(url);
    if (url.endsWith("/oauth2/login")) {
      assert.equal(JSON.parse(options.body).app_id, "demo");
      return Response.json({
        success: true,
        result: {
          authorization: "mock",
          expires_in: 60,
          data: { app: { id: "demo" }, user: { id: "1", name: "Alice" } },
        },
      });
    }
    assert.equal(options.headers.Authorization, "mock");
    return Response.json({ success: true, result: { data: [] } });
  });
  const user = await client.login("alice", "fixture");
  const service = client.eta(user);
  assert.equal((await service.view("2026-12-17")).name, "Alice");
  await service.logout();
  assert.deepEqual(
    urls.map((u) => u.replace("https://api.example.org/test/eta/", "")),
    [
      "oauth2/login",
      "data/meeting_room/query",
      "data/meeting_slot/query",
      "data/meeting_slot/query",
      "oauth2/logout",
    ],
  );
});
test("no app override uses Eta default, expiry propagates", async () => {
  const client = createClient(
    resolveConfig({}, origin),
    async (url, options) => {
      assert.equal(url, origin + "/oauth2/login");
      assert.equal(options.headers["X-App-Id"], undefined);
      assert.ok(!Object.hasOwn(JSON.parse(options.body), "app_id"));
      return Response.json({ success: false, code: "401" });
    },
  );
  await assert.rejects(client.login("alice", "fixture"), { status: 401 });
});
