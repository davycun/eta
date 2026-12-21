# 按版本删除

[通用接口](readme.md) · [响应与错误](response.md) · [示例背景](examples.md)

`POST /{base}/delete` · JSON · Authorization 必填 · 需要目标实体的删除权限及对应数据范围。无必需 Query 参数。用实体前缀替换 {base}，例如 dict 或 data/{code}。

每项传 id 与查询所得 updated_at。删除前核实依赖和业务限制。重放时记录可能已经不存在，检查影响行数。

## 请求体

| 字段 | 要求 | 类型及语义 |
| --- | --- | --- |
| data | 必填 | 对象数组，每项含 id、updated_at |
| extra | 可选 | 模块扩展参数，按模块约定 |

### 字典示例

`POST /dict/delete`

```json
{
  "data": [
    {
      "id": "1001",
      "updated_at": 1700000000000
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
    "rows_affected": 1
  }
}
```

| 字段 | 类型与含义 |
| --- | --- |
| result.rows_affected | 整数，实际影响行数 |

## 异常与重试

[认证失败示例及错误处理](error.md)。400 检查绑定与字段类型，401 重新登录，403 检查授权，服务异常先核对实际结果。不要盲目重放写入，先按业务键或 ID 回查。
