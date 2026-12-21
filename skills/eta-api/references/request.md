# 通用请求

[接口首页](readme.md) · [身份与应用](authentication.md) · [响应](response.md)

拼接顺序是部署根地址、实体前缀、操作。若根地址为 https://example.org/eta，则字典查询地址为 https://example.org/eta/dict/query。使用 POST、application/json 和 Authorization。默认操作只有 detail 需要路径 id，动态实体另需路径 code。不要用数据库表名替代前缀。

| 需求 | 请求要点 |
| --- | --- |
| 新增 | data 是数组，单条也包数组。服务器生成的字段按实体约定省略 |
| 修改或删除指定行 | data 是数组，每项保留字符串 id、整数 updated_at。不要把列表行原样回传 |
| 条件修改 | 顶层 filters 与单个 data 对象。先验证条件及预览范围 |
| 条件删除 | 只传已核实的 filters。分页不能限制写入范围 |
| 查询 | 顶层参数平铺。无参数可传 {}。字段和操作符从契约选择 |
| 业务扩展 | extra 的形状由模块定义。权限条件由服务端注入，客户端不提交内部控制字段 |

## 创建冲突

conflict.columns 是唯一键字段数组，或以 conflict.on_constraint 指定已有约束名。do_nothing 为 true 时遇到冲突跳过。do_updates 是允许覆盖的字段名数组。update_all 可能覆盖多列。只有确认唯一索引、授权及数据库支持后再选择一种冲突策略，默认省略 conflict。跳过的行不能假定已创建。

## 批量更新

默认按行处理，检查每项结果。update 的 single_transaction 为 true 时使用同一事务，遇到执行错误中止。没有匹配版本的行仍须核对实际返回。该参数不能为多次 HTTP 请求提供原子性。

```json
{"single_transaction":true,"data":[{"id":"1001","updated_at":1700000000000,"name":"甲"},{"id":"1002","updated_at":1700000000001,"name":"乙"}]}
```
