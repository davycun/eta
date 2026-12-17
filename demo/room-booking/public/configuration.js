export function resolveConfig(config, origin) {
  const c = config ?? {};
  const url = new URL(String(c.baseurl ?? c.baseUrl ?? "").trim() || origin);
  const path = String(c.basepath ?? c.basePath ?? "").trim();
  if (
    !["http:", "https:"].includes(url.protocol) ||
    url.username ||
    url.password ||
    url.search ||
    url.hash ||
    url.pathname !== "/" ||
    (origin.startsWith("https:") && url.protocol !== "https:") ||
    /[?#\\]/.test(path) ||
    path.split("/").some((p) => p === "." || p === "..")
  ) {
    throw Error("请检查 config.js 中的 API 域名和路径");
  }
  return {
    base: url.origin + ("/" + path).replace(/\/+/g, "/").replace(/\/$/, ""),
    appId: String(c.appId ?? c.app_id ?? "").trim(),
  };
}
