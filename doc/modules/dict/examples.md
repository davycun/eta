# 数据字典

[模块首页](readme.md) · [文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

字典把下拉选项集中存储。namespace 区分业务，category 区分选项集，code 可作为稳定的业务值，name 用于展示，parent_id 用于级联。迁移后按 ID 插入缺失的内置选项。

## 验证初始化数据

`POST /dict/query`

初始化数据包含“居民身份证”等记录。读取 result.data 构建选项，内置记录可能没有 code，可按业务约定使用字符串 id。

```js
await api("/dict/query", {
  "filters": [
    {
      "column": "category",
      "operator": "=",
      "value": "证件类型"
    }
  ],
  "columns": [
    "id",
    "category",
    "name"
  ],
  "page_num": 1,
  "page_size": 10,
  "auto_count": true
})
```

## 创建巡检选项

`POST /dict/create`

同一个 data 数组提交两个选项。首次创建后重查，避免反复插入。

```js
await api("/dict/create", {
  "data": [
    {
      "namespace": "demo",
      "category": "巡检结果",
      "name": "正常",
      "code": "ok"
    },
    {
      "namespace": "demo",
      "category": "巡检结果",
      "name": "异常",
      "code": "issue"
    }
  ]
})
```

## 填充下拉框

`POST /dict/list`

显式请求 code，组件展示 name，提交 code。级联选择需要 parent_id 和 with_tree。

```js
await api("/dict/list", {
  "columns": [
    "id",
    "name",
    "code",
    "order"
  ],
  "filters": [
    {
      "column": "namespace",
      "operator": "=",
      "value": "demo"
    },
    {
      "column": "category",
      "operator": "=",
      "value": "巡检结果"
    }
  ],
  "order_by": [
    {
      "column": "order",
      "asc": true
    }
  ]
})
```

## 联调要点

普通删除与 /dict/tree_delete 影响范围不同。后者根据 recursive_filters 生成递归查询并清理缓存。删除前先预览节点范围，确认没有业务记录依赖。

## 源码入口

[dict/entity.go](../../../pkg/module/dict/entity.go) · [dict_srv/init.go](../../../pkg/module/dict/dict_srv/init.go) · [dict_srv/init_common.go](../../../pkg/module/dict/dict_srv/init_common.go) · [dict_srv/service.go](../../../pkg/module/dict/dict_srv/service.go)
