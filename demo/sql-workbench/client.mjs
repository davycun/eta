export function client(prefix, token) {
  if (!/^([/][\w.-]+)*$/.test(prefix) || prefix.includes(".."))
    throw Error("请使用同源路径");
  return async (action, data = {}) => {
    const r = await fetch(prefix + "/sql/" + action, {
      method: "POST",
      redirect: "error",
      headers: { Authorization: token, "Content-Type": "application/json" },
      body: JSON.stringify(data),
    });
    if (r.ok && action === "download") return r.blob();
    const json = await r.json();
    if (!r.ok || !json.success)
      throw Error(json.message || "应用未启用 SQL 或登录已过期");
    return json.result;
  };
}
export function quoted(name) {
  return '"' + name.replaceAll('"', '""') + '"';
}
export function tree(items, parent = "", depth = 0) {
  return items
    .filter((f) => f.parent === parent)
    .flatMap((f) => [{ ...f, depth }, ...tree(items, f.id, depth + 1)]);
}
