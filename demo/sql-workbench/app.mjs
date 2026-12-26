import { client, quoted, tree } from "./client.mjs";
const $ = (id) => document.getElementById(id);
const el = (tag, text) => {
  const n = document.createElement(tag);
  n.textContent = text;
  return n;
};
let api = () => {
    throw Error("请先连接应用");
  },
  id = "",
  last,
  page = 1,
  meta = {};
function status(msg, bad = false) {
  $("status").textContent = msg;
  $("status").classList.toggle("error", bad);
}
function task(fn) {
  return async () => {
    try {
      await fn();
    } catch (e) {
      status(e.message, true);
    }
  };
}
function on(k, fn) {
  $(k).onclick = task(fn);
}
function btn(text, fn) {
  const b = el("button", text);
  b.onclick = task(fn);
  return b;
}
function panel(text) {
  $("headline").textContent = text;
  $("content").replaceChildren();
  $("panel").showModal();
}
on("connect", () => $("login").showModal());
on("close", () => $("panel").close());
on("cancel", () => $("login").close());
$("auth").onsubmit = (e) => {
  e.preventDefault();
  task(async () => {
    api = client($("base").value.trim(), $("token").value.trim());
    $("token").value = "";
    $("login").close();
    clear();
    $("library").replaceChildren();
    $("tables").replaceChildren();
    $("content").replaceChildren();
    await refresh();
  })();
};
function clear() {
  id = "";
  last = null;
  meta = {};
  $("title").textContent = "即时查询";
  for (const k of ["code", "name", "sql", "parent"]) $(k).value = "";
  $("params").value = "{}";
  $("ttl").value = 0;
  $("code").disabled = false;
  $("grid").replaceChildren();
  status("等待查询");
}
function selected() {
  if (!id) throw Error("请先选择或保存查询");
  return { id };
}
async function load(d) {
  clear();
  id = d.id;
  $("name").value = d.name;
  $("code").value = d.code;
  $("code").disabled = true;
  $("parent").value = d.parent;
  $("title").textContent = d.version ? "发布版 V" + d.version : "未发布";
  try {
    const { draft } = await api("detail", { id });
    if (id !== d.id) return;
    $("sql").value = draft.sql;
    $("ttl").value = draft.cache_ttl;
    meta = { required: draft.required, columns: draft.columns };
  } catch (e) {
    status("未读取源码，仍可按授权执行发布版");
  }
}
function insert(v) {
  const a = $("sql");
  a.setRangeText(quoted(v), a.selectionStart, a.selectionEnd, "end");
  a.focus();
}
async function refresh() {
  const { queries, folders } = await api("list");
  const folder = $("parent").value;
  $("parent").replaceChildren(new Option("根目录", ""));
  $("library").replaceChildren();
  for (const f of [{ id: "", name: "根目录", depth: 0 }, ...tree(folders)]) {
    const group = el("details", "");
    group.open = true;
    group.append(el("summary", f.name));
    group.style.marginLeft = f.depth * 10 + "px";
    if (f.id) {
      $("parent").add(new Option("　".repeat(f.depth) + f.name, f.id));
      group.append(
        btn("编辑", async () => {
          const name = prompt("目录名称", f.name);
          if (!name) return;
          const parent = prompt("上级目录 ID，留空为根目录", f.parent);
          if (parent !== null) {
            await api("folder", { id: f.id, name, parent });
            await refresh();
          }
        }),
        btn("删除", async () => {
          if (confirm("删除空目录？")) {
            await api("remove_folder", { id: f.id });
            await refresh();
          }
        }),
      );
      group.title = f.id;
    }
    for (const d of queries.filter((d) => d.parent === f.id))
      group.append(
        btn(d.name + " · " + (d.version ? "v" + d.version : "草稿"), () =>
          load(d),
        ),
        el("br", ""),
      );
    $("library").append(group);
  }
  $("parent").value = folder;
  $("tables").replaceChildren();
  for (const t of await api("tables")) {
    const group = el("details", "");
    group.append(
      el("summary", t.name + " " + t.title),
      btn("插入表名", () => insert(t.name)),
    );
    for (const f of t.fields)
      group.append(
        el("br", ""),
        btn(f.name + " · " + f.type, () => insert(f.name)),
      );
    $("tables").append(group);
  }
}
on("new", clear);
on("refresh", refresh);
on("addFolder", async () => {
  const name = prompt("新目录名称，创建在当前所选目录下");
  if (name) {
    await api("folder", { name, parent: $("parent").value });
    await refresh();
  }
});
on("save", async () => {
  const d = await api("save", {
    ...meta,
    id,
    code: $("code").value,
    name: $("name").value,
    parent: $("parent").value,
    sql: $("sql").value,
    cache_ttl: +$("ttl").value,
  });
  id = d.id;
  $("code").disabled = true;
  status("草稿已保存");
  await refresh();
});
on("publish", async () => {
  selected();
  const note = prompt("发布服务器上已保存的草稿。请输入版本说明");
  if (note !== null) {
    const d = await api("publish", { id, note });
    $("title").textContent = "发布版 V" + d.version;
    await refresh();
    status("已发布");
  }
});
on("history", async () => {
  const vs = await api("history", selected());
  panel("历史版本");
  for (const v of vs)
    $("content").append(
      el(
        "pre",
        "V" +
          v.version +
          "　" +
          v.created_at +
          "　" +
          v.note +
          "\n" +
          v.definition.sql,
      ),
      btn("回滚到 V" + v.version, async () => {
        if (confirm("用此快照生成新的发布版本？")) {
          const d = await api("rollback", { id, version: v.version });
          $("panel").close();
          $("title").textContent = "发布版 V" + d.version;
          await refresh();
        }
      }),
    );
});
on("logs", async () => {
  const logs = await api("logs", {});
  panel("最近执行记录");
  for (const a of logs)
    $("content").append(
      el(
        "p",
        [
          a.created_at,
          a.creator_id,
          a.action,
          a.code,
          a.status,
          a.ms + "ms",
          a.rows + " 行",
          a.hit ? "缓存" : "",
        ].join("　"),
      ),
    );
});
async function run(action, n = 1, body) {
  if (!action) throw Error("请先执行查询");
  const input = body || {
    ...(action === "query" ? { sql: $("sql").value } : selected()),
    params: JSON.parse($("params").value),
    page_size: +$("size").value,
    count: $("count").checked,
  };
  status("查询中…");
  $("grid").replaceChildren();
  last = null;
  const r = await api(action, { ...input, page_num: n });
  last = { action, input };
  page = r.page_num;
  $("page").textContent = page;
  $("size").value = r.page_size;
  const table = el("table", ""),
    head = table.createTHead().insertRow();
  for (const col of r.columns) head.append(el("th", col));
  const tbody = table.createTBody();
  for (const row of r.rows) {
    const tr = tbody.insertRow();
    for (const v of row) tr.append(el("td", v ?? "NULL"));
  }
  $("grid").append(table);
  status(
    r.rows.length + " 行" + (r.total != null ? " / 共 " + r.total + " 行" : ""),
  );
}
for (const k of ["query", "execute", "debug"]) on(k, () => run(k));
on("prev", () => page > 1 && run(last?.action, page - 1, last?.input));
on("next", () => run(last?.action, page + 1, last?.input));
on("export", async () => {
  if (!last || last.action === "debug") throw Error("请先执行即时查询或发布版");
  const call = api,
    { page_size, count, ...input } = last.input;
  if (!confirm("按上次查询条件导出全部匹配记录？")) return;
  const ref = await call("export", input);
  for (let n = 0; n < 150 && call === api; n++) {
    const r = await call("progress", ref);
    status("导出 " + r.status);
    if (r.status === "失败") throw Error("导出失败");
    if (r.status === "已完成") {
      const url = URL.createObjectURL(await call("download", ref)),
        a = el("a", "");
      a.href = url;
      a.download = "report.xlsx";
      a.click();
      setTimeout(() => URL.revokeObjectURL(url), 30000);
      return;
    }
    await new Promise((resolve) => setTimeout(resolve, 1000));
  }
  status("任务 ID " + ref.id);
});
on("remove", async () => {
  const selectedQuery = selected();
  if (!confirm("删除当前查询及全部历史版本？此操作无法撤销。")) return;
  await api("delete", selectedQuery);
  clear();
  await refresh();
});
