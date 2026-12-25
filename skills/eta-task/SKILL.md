---
name: eta-task
description: 对接 Eta 的 XLSX 异步导入导出、本人任务进度、失败行查询和结果下载。
---

仅在目标环境和写入范围已获授权时提交。不要使用通用 /task/query 和 /task/detail 轮询。

# 导出 XLSX

在含代理前缀的 API 基址下，使用当前用户和 APP 向 POST /{base}/export 提交 filters、order_by 和 export_fields，例如 `{"export_fields":[{"field":"id","name":"编号"}]}`。省略条件将导出所有可见记录，先核实范围。保存 result.data.id，用 POST /task/export/{id} 轮询。合并中继续等待，已完成后 POST /task/export/{id}/download 读取二进制。失败查看 fail_reason，403 核对权限和数据变化，410 表示结果不可用。不要保存错误 JSON 为 Excel。

# 从 XLSX 异步新增记录

先在当前 APP 用本人身份通过 File 上传 XLSX，取得 file_id。仅接受本人具有上传记录的普通文件，不接受路径、URL 或 Drive 专属上传。后续请求沿用相同的 Authorization 和 APP。

## 提交

向目标实体发送 `POST /{base}/import`。例如 `/user/import` 使用 User 的新增字段，必填表头包括 account、password、name。密码会留在原始文件中，需按敏感文件管理。`/data/{code}/import` 使用当前 APP 下该编码对应的动态表，列名取 fields[].name。请求体不指定表名。

```json
{"file_id":"123456789","batch_size":500}
```

可选整数 `batch_size` 指定每批最多处理的非空数据行数，范围 1–10000。省略时使用实体的 `ServiceConfig.ImportBatchSize`，未配置时默认 1000。宽表会按字段数自动调低批量，预留 SQL 参数空间。例如 2300 行有效数据按 1000 行分为 1000、1000、300 三批。

- 首张工作表第一行使用可新增字段的 JSON 名称，顺序不限。可省略可选列。未知列、重复列、空表头、缺少 required 列或包含 id、creator_id 等系统列时返回 400，不建任务。
- 例如 `/dict/import` 的表头可为 namespace、name、order 三列。空单元格省略，整行空白跳过。文本编号用文本格式，数字填原值，布尔值用 true、false、1 或 0，复杂值用 JSON。按原始值读取，日期请按实体要求填文本。
- 文件上限 10 MiB，解压上限 64 MiB，单元格内容合计上限 32 MiB，最多 256 列和 10000 行数据（含中间空行）。每个进程最多同时处理 4 个导入。
- 目标须开放新增和导入，使用单一目标库。菜单需同时允许目标的 import、create 及任务查询路径。任务表自身不接受导入。逐行校验，合格记录在每批内一起调用 Create，不覆盖旧数据。

## 跟踪结果

提交成功后保存 result.data.id，使用 `POST /task/import/{id}` 查询，无需请求体。只允许创建者在同一 APP 查看。两次响应的 result.data 都是任务对象。以下为一次查询示例。

```json
{"code":"200","success":true,"message":"ok","result":{"data":{"id":"123","tbl":"t_dictionary","name":"XLSX 导入","status":"已完成","total":3,"processed_count":3,"fail_count":1,"fail_reason":[{"row":4,"reason":"order 格式错误"}]}}}
```

后台按文件顺序分批读取，每批使用独立事务，完成一批后更新进度。校验失败的行直接跳过。目标 INSERT 遇到可识别的数据约束错误且回滚成功时，按原顺序二分重试，直到定位具体失败行。每次重试都从原始单元格重新构建实体。存在不可重复的 Hook 副作用时，服务端应设置 `ServiceConfig.DisableImportRetry`。权限、Hook、连接、事务结果不明等错误会中止任务，已提交的批次保留。

已完成表示遍历结束，成功数为 processed_count 减 fail_count。fail_reason 中的 row 从工作表第 1 行开始计数。单行失败会继续处理后续行，成功记录保留。失败表示任务中断。进程重启后任务不会自动续跑，状态可能停留在处理中。超时或中断后先按业务键回查，仅重传确认未写入的行。
