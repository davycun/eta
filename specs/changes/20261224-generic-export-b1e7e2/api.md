# 导出 HTTP 契约

POST /{base}/export 接收 filters、order_by、export_name 与 export_fields（field 和可选 name），返回 result.data.id。拒绝客户端分页、路径和权限覆盖。POST /task/export/{id} 返回本人任务进度。POST /task/export/{id}/download 只在已完成且仍有权时返回 XLSX。失败走框架错误响应。正式契约以实施后的 doc/api/export.md 和 OpenAPI 为准。
