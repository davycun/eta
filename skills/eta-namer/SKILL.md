---
name: eta-namer
description: 在前端项目中实现关联 ID 的名称回显与批量解析。用于对接 Eta 后端的 /id_name。
---

# 批量解析名称

收集当前页非空 ID 并去重，按 ID 合并结果。空集合跳过接口，处理缺失姓名。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

名称服务一次解析多个 ID，再按 namespace 筛选。结果是记录数组，包含 id、name 等字段。适合列表展示关联对象，避免逐行发请求。

## 批量回显

`POST /id_name`

先去重，再按记录 ID 建立映射。没有匹配时检查对象是否纳入名称服务以及命名空间是否正确。

```js
await api("/id_name", {
  "ids": [
    "ID_1",
    "ID_2"
  ],
  "namespace": "demo"
})
```

## 合并到列表

`POST /id_name`

rows 代表带 owner_id 的业务列表。按 ID 关联，避免依赖响应顺序。

```js
const ids = [...new Set(rows.map(row => row.owner_id).filter(Boolean))]
const { data = [] } = ids.length ? await api("/id_name", { ids }) : {}
const names = new Map(data.map(item => [item.id, item.name]))
const labels = rows.map(row => names.get(row.owner_id) ?? "未匹配")
```

## 联调要点

空 ids 会进入全量读取逻辑。当前页没有待解析对象时直接跳过请求。
