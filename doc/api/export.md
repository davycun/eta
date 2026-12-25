# 异步导出 XLSX

在同一 APP 使用提交者的 Authorization。目标必须开放 query 和 export，并允许访问任务进度及下载路径。旧版默认 export 可能只返回空 HTTP 200，务必检查 success 和 result.data.id。

## 1. 提交

向 `POST /dict/export` 发送 JSON。动态表替换为 `POST /data/{code}/export`，使用当前模板的业务列。

```json
{
  "export_name": "巡检字典",
  "filters": [{"column":"namespace","operator":"=","value":"inspection"}],
  "order_by": [{"column":"order","asc":true}],
  "export_fields": [{"field":"id","name":"编号"},{"field":"name","name":"名称"}]
}
```

- 空对象或空 filters 会导出全部可见记录。用 id 的 in 条件导出勾选行。只传普通列条件或嵌套条件组，暂不支持表达式、树形参数、客户端分页或权限覆盖。排序末尾自动补 id 升序作为唯一顺序，已指定 id 时沿用请求。
- export_fields 按数组顺序输出，field 用字段名，name 省略时用字段名。省略数组时按实体默认可用的平面业务字段生成。未知、重复、受限及复杂字段可能被拒绝。文件名不能包含路径。单元格按文本写入，空值留空，零匹配也生成表头。
- 成功后保存 result.data.id。参数错误、未授权、任务繁忙或无可用存储时检查错误消息，不要把提交成功当成可以下载。

## 2. 查询本人进度

调用 `POST /task/export/{id}`，无需请求体。适当间隔轮询，遇到终态停止。

```json
{"code":"200","success":true,"message":"ok","result":{"data":{"id":"123","tbl":"t_dictionary","status":"合并中","total":2300,"processed_count":2300}}}
```

处理中按完成批次累计 processed_count，统计结束前 total 可能为零。合并中包含保存结果的时间。即使 processed_count 等于 total 也要等 status 为已完成。失败时查看 fail_reason，检查条件、限额和存储，修复后重新提交。

## 3. 下载最终文件

调用 `POST /task/export/{id}/download`，无需请求体。成功返回 Excel 二进制流，文件名见 Content-Disposition。错误返回 JSON，请先检查 HTTP 状态和媒体类型。任务不存在或不属于当前用户返回 404，并发已满返回 429，稍后重试。未完成或失败返回 409，结果已过期返回 410。下载时重新检查目标权限并重跑查询，比对行、顺序和导出值。数据变化也会导致校验失败，请重新导出。无法通过校验时返回 403。

## 运行条件

服务端需要迁移 APP 内部导出结果表、配置私有默认存储并运行清理任务。并发批次按顺序合并，不提供并发修改时的快照保证。默认每批 1000 行，每任务 2 个工作协程，每进程同时处理 2 个任务或下载校验。最多 10 万行、256 列，每格最多 32767 个字符。分批文件累计和最终文件分别限制 100 MiB。单次任务须在一小时内完成，成品默认保留 24 小时，过期后由服务定期清理。启动前可调用 service.ConfigureExport 设置 ExportLimits。多实例需共享存储和配置。

字典及动态表已通过本地 PostgreSQL、Redis 和本地存储集成测试。自定义 Query 需支持 OnlyCount、稳定分页并返回包含字符串 id 的列表。其他数据库、远程存储与自定义模块需按部署验证。
