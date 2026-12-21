# 按版本更新

[通用接口](readme.md) · [响应与错误](response.md) · [示例背景](examples.md)

`POST /{base}/update` · JSON · Authorization 必填 · 需要目标实体的编辑权限及对应数据范围。无必需 Query 参数。用实体前缀替换 {base}，例如 dict 或 data/{code}。

每项携带 id、最新 updated_at 和要修改的字段。逐项检查 success_data 与 err_data，不能只看 HTTP 状态。重试前读取新版本。显式写零值见[字段选择](columns.md)。

## 请求体

| 字段 | 要求 | 类型及语义 |
| --- | --- | --- |
| data | 必填 | 对象数组，每项含 id、updated_at 和补丁 |
| extra | 可选 | 模块扩展参数，按模块约定 |
| single_transaction | 可选 | 布尔值，默认 false。开启后按同一事务处理，仍需核对逐行结果 |
| columns | 可选 | 字段名数组。默认由实体决定，参见[列规则](columns.md) |

### 字典示例

`POST /dict/update`

```json
{
  "data": [
    {
      "id": "1001",
      "updated_at": 1700000000000,
      "name": "edited"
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
    "rows_affected": 1,
    "data": {
      "success_data": [
        {
          "id": "1001",
          "updated_at": 1700000000100
        }
      ],
      "err_data": []
    }
  }
}
```

| 字段 | 类型与含义 |
| --- | --- |
| result.rows_affected | 整数，实际影响行数 |
| result.data | 对象，success_data 为成功记录数组，err_data 为失败项，失败时可能缺少成功数组 |

## 异常与重试

[认证失败示例及错误处理](error.md)。400 检查绑定与字段类型，401 重新登录，403 检查授权，服务异常先核对实际结果。不要盲目重放写入，先按业务键或 ID 回查。
