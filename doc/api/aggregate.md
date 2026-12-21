# 分组聚合

[通用接口](readme.md) · [响应与错误](response.md) · [示例背景](examples.md)

`POST /{base}/aggregate` · JSON · Authorization 必填 · 需要目标实体的读取权限及对应数据范围。无必需 Query 参数。用实体前缀替换 {base}，例如 dict 或 data/{code}。

先按 filters 选行，再分组，每组返回一行。having 在分组后筛选，如 [{"column":"id","agg_func":"count","operator":">","value":1}]。items 为示例别名。

## 请求体

| 字段 | 要求 | 类型及语义 |
| --- | --- | --- |
| extra | 可选 | 模块扩展参数，按模块约定 |
| filters | 可选 | [Filter 数组](filters/readme.md)，默认不限制业务范围 |
| page_num | 可选 | 整数，从 1 开始，默认 1 |
| page_size | 可选 | 整数，默认 10 |
| order_by | 可选 | [排序数组](order-by.md)，每项含 column 与 asc |
| auto_count | 可选 | 布尔值，默认 false，开启后同时计数 |
| group_columns | 可选 | 分组字段名数组，不分组时省略 |
| aggregate_columns | 必填 | 数组，column 指定字段，agg_func 指定函数，alias 指定结果键 |
| having | 可选 | 分组条件数组，使用聚合列、函数、比较符和值 |

### 字典示例

`POST /dict/aggregate`

```json
{
  "filters": [
    {
      "column": "namespace",
      "operator": "=",
      "value": "doc_demo"
    }
  ],
  "group_columns": [
    "category"
  ],
  "aggregate_columns": [
    {
      "column": "id",
      "agg_func": "count",
      "alias": "items"
    }
  ]
}
```

## 成功响应

示例只保留相关字段。ID 和版本为示意值。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "page_num": 1,
    "page_size": 10,
    "data": [
      {
        "category": "demo",
        "items": 2
      }
    ]
  }
}
```

| 字段 | 类型与含义 |
| --- | --- |
| result.page_num | 整数，当前页 |
| result.page_size | 整数，每页容量 |
| result.data | 数组，分组字段与聚合别名键值 |

## 异常与重试

[认证失败示例及错误处理](error.md)。400 检查绑定与字段类型，401 重新登录，403 检查授权，服务异常先核对实际结果。只读操作可重试，数据可能发生变化。
