# 任务记录与导入导出边界

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 查询本人导入任务

按[导入说明](../../api/import.md)提交 XLSX 后，调用 `POST /task/import/:id`。检查 result.data.status 和 fail_count，按 fail_reason 中的行号定位错误。任务记录在当前 APP，即使目标实体在平台库。

导出仍预留。导入进度使用专用查询路径，避免依赖通用任务路由的开放范围。
