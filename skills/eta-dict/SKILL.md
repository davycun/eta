---
name: eta-dict
description: 在前端项目中实现字典、下拉选项、级联与分类维护。用于对接 Eta 后端的 /dict/query、/dict/create、/dict/list。
---

# 数据字典

确定 namespace 和 category。表单展示 name，存储约定的 code 或字符串 ID。变更后刷新该分类缓存。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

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
