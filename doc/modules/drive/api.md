# Drive HTTP 参考

[模块首页](readme.md) · [请求示例](examples.md) · [控制器](../../../pkg/module/drive/http.go)

所有请求使用 POST 和 Authorization。下表六项使用 application/json，无路径或 URL 查询参数。JSON 请求体上限 1 MiB。顶层和嵌套的未知字段会被拒绝。以下每项均要求当前 APP 的登录身份。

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

## 上传和续传

以下均为 POST，携带当前 APP 用户的 Authorization。每一步都要求目标目录 Create。parent_id 是目录字符串 ID，个人根目录可用 personal 查询得到。JSON 字段严格校验。二进制请求使用 application/octet-stream，查询参数按 URL 编码，浏览器发送 File 或 Blob，由浏览器设置 Content-Length。

| 地址 | 请求 | 成功时的 result |
| --- | --- | --- |
| /drive/upload/init | JSON，必填 parent_id、name 字符串、size 非负整数字节数、sha256 完整文件的 64 位十六进制摘要 | 上传计划。reused 已创建逻辑文件，ordinary 等待发送文件，multipart 等待分片 |
| /drive/upload | 查询参数 parent_id、name 必填，sha256 可选。请求体为完整文件 | mode 为 ordinary、drive_id、实际 name、size |
| /drive/upload/part | 查询参数 parent_id、task_id 字符串和 part_number 整数均必填。请求体为这一片字节 | part_number，从 1 开始 |
| /drive/upload/progress | JSON，必填 parent_id、task_id 字符串 | multipart 或 completed 计划 |
| /drive/upload/complete | 同 progress。服务端校验全部分片、总长度和摘要 | completed 计划，包含 drive_id |

name 为单个文件名，禁止空白名、路径分隔符、换行、NUL、单点和双点。目录内重名自动编号。计划包含 mode、name、size、sha256，完成写入才有字符串 drive_id。仅当当前用户有匹配源文件的 Read 和 Usage 且通过数据范围检查时，才允许秒传。仅知道摘要时仍需发送字节。普通上传可跳过 init，默认上限 50 MiB，实际按服务配置。

分片计划另有 task_id、part_size（字节）、part_count、part_concurrency（建议并发数）、expires_at（Unix 毫秒）。received 是已接收的分片编号数组，缺省按空数组处理。除最后一片外必须传满 part_size。新片确认后刷新有效期，默认 24 小时。任务限定当前 APP、用户和原目录，不可交给 File 直传接口。

例如上传三字节文件 abc，先 POST /drive/upload/init。

```json
{"parent_id":"101","name":"a.txt","size":3,"sha256":"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"}
```

若返回 ordinary，向 /drive/upload?parent_id=101&name=a.txt 发送原始字节，响应示例为

```json
{"code":"200","success":true,"message":"ok","result":{"mode":"ordinary","drive_id":"103","name":"a.txt","size":3}}
```

普通上传和秒传重放会新增逻辑文件，超时先回查目录。有效任务在原目录重复 complete 返回同一个 drive_id。400 检查文件类型、大小和摘要，403 检查目录授权，404 核对任务归属，409 查进度补片，已传内容冲突需重新初始化，410 任务过期，503 提交结果未知，先查进度或目录。不要盲目重传。

## 获取下载或预览地址

POST /drive/access，JSON 必填 id（逻辑文件字符串 ID）、purpose（download 或 preview）。mode 可省略或传空字符串，自动优先使用支持签名的存储。proxy 强制走 File，direct 强制存储签名，本地磁盘指定 direct 返回 400。请求需要 Read 和 Usage，并受数据范围限制。目录、无权或不存在的资源返回 403。只允许逻辑 ID，传入 file_id 等额外字段返回 400。

```json
{"id":"103","purpose":"download","mode":"proxy"}
```

```json
{"code":"200","success":true,"message":"ok","result":{"url":"/file/content?token=REDACTED","mode":"proxy","expires_at":"2026-12-21T10:05:00Z"}}
```

url 为可访问的字符串地址，mode 为 proxy 或 direct，expires_at 是 RFC 3339 时间。每次调用都重新授权并签发。默认有效 300 秒，期限内可重复读取。撤权会阻止后续签发，已发链接可能持续有效至到期。禁止记录或长期保存完整链接。preview 提供文件访问地址，尚未接入 kkFileView 转换。真实 OSS 和 MinIO 直连待联调。

## 复制与删除

以下三个接口均用 POST、application/json 和当前登录用户的 Authorization。无 URL 参数，ID 均为字符串。复制和删除只操作当前 APP 的逻辑记录。

| 路径 | 请求字段 | 权限和返回 |
| --- | --- | --- |
| /drive/copy | id 为源文件 ID，parent_id 为目标目录 ID，均必填。name 可选字符串，空或省略沿用原名 | 源文件 Read 和 Usage，目标目录 Create。返回 Page，data 仅含新文件 |
| /drive/delete | data 非空数组，每项必填 id 和正整数 updated_at，ID 不可重复。recursive 可选布尔值，默认 false | 逐项 Delete，成功无 result |
| /drive/delete_by_filters | filters 必填，规则与 update_by_filters 相同。recursive 同上 | 命中项和递归子项逐项 Delete，成功无 result |

复制只支持文件。副本共用物理内容，获得独立 ID，继承目标目录权限，不复制原直接授权。重复请求会再次复制并自动编号。例如 POST /drive/copy

```json
{"id":"103","parent_id":"101"}
```

```json
{"code":"200","success":true,"message":"ok","result":{"parent_id":"101","total":1,"data":[{"id":"104","name":"a (2).txt","type":2,"updated_at":1700000000123,"inherit_auth":true}]}}
```

删除上述副本时 POST /drive/delete

```json
{"data":[{"id":"104","updated_at":1700000000123}]}
```

按条件删除指定目录下同名子目录及全部内容时 POST /drive/delete_by_filters

```json
{"filters":[{"column":"parent_id","operator":"=","value":"101"},{"column":"name","operator":"=","value":"草稿"},{"column":"type","operator":"=","value":1}],"recursive":true}
```

两种删除成功均返回

```json
{"code":"200","success":true,"message":"ok"}
```

根目录禁止删除。非空目录必须显式设置 recursive 为布尔值 true，子项无需匹配原过滤条件。版本检查只覆盖按 ID 提交的记录。任一项失败整批回滚。400 检查字段或根目录，403 表示无权、目标不存在或条件无匹配，409 表示版本变化或非空目录。刷新后重新确认，禁止自动开启递归或重放条件删除。

删除会清除直接授权，不提供恢复。Drive 不检查业务引用。已删除的 drive_id 不能再签发新链接，共用内容的其他副本及直接引用 file_id 的业务不受影响。已签发链接仍遵循原有效期。
