# 统计记录数

[通用接口](readme.md) · [响应与错误](response.md) · [示例背景](examples.md)

`POST /{base}/count` · JSON · Authorization 必填 · 需要目标实体的读取权限及对应数据范围。无必需 Query 参数。用实体前缀替换 {base}，例如 dict 或 data/{code}。

读取 result.total ?? 0。不要将 page_size 当作数量。写入前计数只反映当前快照，无法锁定后续写入范围。

## 请求体

| 字段 | 要求 | 类型及语义 |
| --- | --- | --- |
| extra | 可选 | 模块扩展参数，按模块约定 |
| filters | 可选 | [Filter 数组](filters/readme.md)，默认不限制业务范围 |

### 字典示例

`POST /dict/count`

```json
{
  "filters": [
    {
      "column": "namespace",
      "operator": "=",
      "value": "doc_demo"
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
    "total": 2
  }
}
```

| 字段 | 类型与含义 |
| --- | --- |
| result.page_num | 整数，当前页 |
| result.page_size | 整数，每页容量 |
| result.total | 整数，匹配总数，零值可能省略 |

## 异常与重试

[认证失败示例及错误处理](error.md)。400 检查绑定与字段类型，401 重新登录，403 检查授权，服务异常先核对实际结果。只读操作可重试，数据可能发生变化。
