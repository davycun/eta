# 按条件更新

[通用接口](readme.md) · [响应与错误](response.md) · [示例背景](examples.md)

`POST /{base}/update_by_filters` · JSON · Authorization 必填 · 需要目标实体的编辑权限及对应数据范围。无必需 Query 参数。用实体前缀替换 {base}，例如 dict 或 data/{code}。

data 是一个补丁对象。作用于全部匹配记录，不按页限制，也没有逐行版本检查。重放可能更新新匹配的行。 先用同一组[条件](filters/readme.md)查询和计数。空条件或无效条件必须在客户端阻止提交。

## 请求体

| 字段 | 要求 | 类型及语义 |
| --- | --- | --- |
| data | 必填 | 单个对象，包含目标字段 |
| extra | 可选 | 模块扩展参数，按模块约定 |
| filters | 必填 | [Filter 数组](filters/readme.md)，默认不限制业务范围 |
| columns | 可选 | 字段名数组。默认由实体决定，参见[列规则](columns.md) |

### 字典示例

`POST /dict/update_by_filters`

```json
{
  "filters": [
    {
      "column": "namespace",
      "operator": "=",
      "value": "doc_demo"
    }
  ],
  "data": {
    "remark": "checked"
  }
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
    "rows_affected": 2
  }
}
```

| 字段 | 类型与含义 |
| --- | --- |
| result.rows_affected | 整数，实际影响行数 |

## 异常与重试

[认证失败示例及错误处理](error.md)。400 检查绑定与字段类型，401 重新登录，403 检查授权，服务异常先核对实际结果。不要盲目重放写入，先按业务键或 ID 回查。
