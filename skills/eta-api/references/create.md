# 新增记录

[通用接口](readme.md) · [响应与错误](response.md) · [示例背景](examples.md)

`POST /{base}/create` · JSON · Authorization 必填 · 需要目标实体的创建权限及对应数据范围。无必需 Query 参数。用实体前缀替换 {base}，例如 dict 或 data/{code}。

单条也用数组。每项遵循实体新增约束。重复提交可能新增重复记录或触发唯一约束，超时先按业务键回查。读取返回的 id 和 updated_at。

## 请求体

| 字段 | 要求 | 类型及语义 |
| --- | --- | --- |
| data | 必填 | 实体对象数组，包含实体必填字段 |
| extra | 可选 | 模块扩展参数，按模块约定 |
| conflict | 可选 | 对象，冲突处理见[请求约定](request.md) |

### 字典示例

`POST /dict/create`

```json
{
  "data": [
    {
      "namespace": "doc_demo",
      "category": "demo",
      "name": "note",
      "code": "a"
    },
    {
      "namespace": "doc_demo",
      "category": "demo",
      "name": "memo",
      "code": "b"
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
    "rows_affected": 2,
    "data": [
      {
        "id": "1001",
        "updated_at": 1700000000000
      },
      {
        "id": "1002",
        "updated_at": 1700000000000
      }
    ]
  }
}
```

| 字段 | 类型与含义 |
| --- | --- |
| result.rows_affected | 整数，实际影响行数 |
| result.data | 数组，新增记录的字符串 id 与毫秒版本 updated_at |

## 异常与重试

[认证失败示例及错误处理](error.md)。400 检查绑定与字段类型，401 重新登录，403 检查授权，服务异常先核对实际结果。不要盲目重放写入，先按业务键或 ID 回查。
