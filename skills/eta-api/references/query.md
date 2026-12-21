# 分页查询

[通用接口](readme.md) · [响应与错误](response.md) · [示例背景](examples.md)

`POST /{base}/query` · JSON · Authorization 必填 · 需要目标实体的读取权限及对应数据范围。无必需 Query 参数。用实体前缀替换 {base}，例如 dict 或 data/{code}。

不传条件时请求可见范围的第一页。返回项可能附加必要字段。列表刷新时保持稳定排序。更多场景见[综合示例](examples.md)。

## 请求体

| 字段 | 要求 | 类型及语义 |
| --- | --- | --- |
| extra | 可选 | 模块扩展参数，按模块约定 |
| filters | 可选 | [Filter 数组](filters/readme.md)，默认不限制业务范围 |
| columns | 可选 | 字段名数组。默认由实体决定，参见[列规则](columns.md) |
| exclude_columns | 可选 | 排除字段名数组 |
| page_num | 可选 | 整数，从 1 开始，默认 1 |
| page_size | 可选 | 整数，默认 10 |
| order_by | 可选 | [排序数组](order-by.md)，每项含 column 与 asc |
| auto_count | 可选 | 布尔值，默认 false，开启后同时计数 |
| recursive_filters | 可选 | [递归起点](recursive.md)，仅适用于层级实体 |
| with_tree | 可选 | 布尔值，默认 false，参见[树结构](tree.md) |
| is_up | 可选 | 布尔值，默认向下，true 向上 |
| tree_depth | 可选 | 递归深度，按模块限制 |

### 字典示例

`POST /dict/query`

```json
{
  "filters": [
    {
      "column": "namespace",
      "operator": "=",
      "value": "doc_demo"
    }
  ],
  "columns": [
    "id",
    "name",
    "updated_at"
  ],
  "order_by": [
    {
      "column": "id",
      "asc": true
    }
  ],
  "auto_count": true,
  "page_num": 1,
  "page_size": 10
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
    "total": 2,
    "data": [
      {
        "id": "1001",
        "updated_at": 1700000000000,
        "name": "note"
      },
      {
        "id": "1002",
        "updated_at": 1700000000000,
        "name": "memo"
      }
    ]
  }
}
```

| 字段 | 类型与含义 |
| --- | --- |
| result.page_num | 整数，当前页 |
| result.page_size | 整数，每页容量 |
| result.total | 整数，匹配总数，零值可能省略 |
| result.data | 实体数组，字段见[公共字段](base-entity.md)与目标模块 |

## 异常与重试

[认证失败示例及错误处理](error.md)。400 检查绑定与字段类型，401 重新登录，403 检查授权，服务异常先核对实际结果。只读操作可重试，数据可能发生变化。
