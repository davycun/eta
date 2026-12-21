# Drive HTTP 参考

[模块首页](readme.md) · [请求示例](examples.md) · [控制器](../../../pkg/module/drive/http.go)

全部使用 POST、application/json、Authorization。无路径或 URL 查询参数，请求体上限 1 MiB。顶层和嵌套的未知字段会被拒绝。以下每项均要求当前 APP 的登录身份。

| 地址 | JSON 参数及类型 | 权限与副作用 | 成功 result |
| --- | --- | --- | --- |
| /drive/query | view 必填字符串，parent_id 条件必填字符串，keyword 可选字符串，page_num、page_size 可选整数 | Read。首次 personal 初始化根目录，可重复 | Page |
| /drive/create | data 数组恰好一项，type 必须为整数 1，name 必填字符串，parent_id 字符串 | 父目录 Create。空父 ID 表示管理员创建团队根。重复请求会自动编号 | Page，仅一个新增项 |
| /drive/update | data 非空数组，每项含 id 字符串、updated_at 正整数及 Patch，不可重复 ID | 逐条逐字段授权，版本变化需回查 | 无业务数据 |
| /drive/update_by_filters | filters 非空数组和单个 data 补丁 | 全部命中项逐条鉴权，重放可能扩大范围 | 无业务数据 |
| /drive/grant | id、to_table、to_id 必填字符串，auth_type 必填整数 1–31 | Admin。替换一条直接授权，重复设置相同值不叠加 | 无业务数据 |
| /drive/revoke | id、to_table、to_id 必填字符串 | Admin。删除指定直接关系，不影响继承，可重复 | 无业务数据 |

## 参数与返回模型

- view 取 personal、team、shared 或 children。仅 children 要求非空 parent_id，其余视图省略。keyword 只搜索当前层。page_num 默认 1，page_size 默认 20，上限 200。
- Patch 至少一个字段。name 字符串要求 Edit。parent_id 字符串要求对象和源目录 Edit、目标目录 Create，扩大权限还需对象 Admin。inherit_auth 布尔值要求 Admin。根目录不能通用更新。
- filters 每项含 column、operator、value。仅支持 =，每列一次，parent_id 和 name 的值为非空字符串，type 为整数 1 或 2。全部条件取交集。
- to_table 取 t_user、t_role、t_department。to_id 是对应主体的字符串 ID。auth_type 位值见[权限矩阵](../../../specs/drive/permissions.md)。
- Page 包含 total 整数、data 数组，可能附带 parent_id 字符串。每行含 id、name 字符串，type 整数（1 目录、2 文件），updated_at 毫秒整数，inherit_auth 布尔值。共享项不泄露上级路径。

## 请求与响应

`POST /drive/query`

```json
{"view":"children","parent_id":"101","keyword":"合同"}
```

```json
{"code":"200","success":true,"message":"ok","result":{"parent_id":"101","total":1,"data":[{"id":"102","type":1,"name":"合同","updated_at":1700000000000,"inherit_auth":true}]}}
```

更新和授权成功示例：

```json
{"code":"200","success":true,"message":"ok"}
```

失败示例：

```json
{"code":"403","message":"Drive 资源不存在或无权操作"}
```

400 校验字段和目录环，401 重新登录，403 检查访问权，409 刷新记录后重新确认，500 写入前先回查。其余五个操作的完整请求见[前端场景](examples.md)。
