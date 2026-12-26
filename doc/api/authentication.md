# 身份与应用

[通用 API](readme.md) · [请求](request.md)

1. 使用目标服务的 API 根地址，保留反向代理路径。向 `POST /oauth2/login` 发送 JSON，字段为 username、password，以及需要指定应用时的 app_id。
2. 核实返回的应用和用户，原样发送 `Authorization: <authorization>`。不要额外拼接 Bearer。前端使用当前用户会话，开发阶段管理员凭据不得写入客户端。
3. 所有 ID 都当字符串处理。切换 APP 后重新发现模板、字段与权限。认证成功不代表具备接口权限、数据权限或某个字段的修改权。
4. 传输加密、验证码或多应用选择按部署的登录流程处理。401 停止重试并重新认证，403 保留登录态并核对授权。

公开问卷允许无令牌向 ready 且 public 的模板提交 POST /data/{code}/create，须提供 X-App-Id。查询和模板定义仍需登录，无效令牌不会降级为匿名。

普通请求示例，变量来自当前会话。

```js
const r = await fetch(baseURL + "/dict/query", {
  method: "POST",
  headers: { Authorization: authorization, "Content-Type": "application/json" },
  body: JSON.stringify({ page_size: 10 })
})
const envelope = await r.json()
if (!r.ok || !envelope.success) throw new Error(envelope.message || "请求失败")
const rows = envelope.result?.data ?? []
```
