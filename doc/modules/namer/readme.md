# 批量解析名称

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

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

## 源码入口

[namer_srv/controller.go](../../../pkg/module/namer/namer_srv/controller.go) · [namer/entity.go](../../../pkg/module/namer/entity.go)
