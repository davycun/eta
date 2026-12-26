---
name: eta-sql
description: 在启用 Eta 自定义 SQL 的应用中发现可用模板表、执行只读多表报表、管理预定义 SQL 草稿和版本以及导出 XLSX。
---

# Eta 自定义 SQL

先确认目标 APP 和操作范围。使用已获授权的本机环境 ETA_API_URL（包含代理前缀）及 ETA_AUTHORIZATION（原样登录凭据）。使用 Node 22 以上版本，从本技能目录运行。脚本不保存认证信息，受传输加密保护的部署改用宿主的协议客户端。

1. `echo '{}' | node scripts/sql.mjs tables` 获取可见物理表和字段。只引用此列表里的真实物理表，不拼接用户输入。
2. `echo '{"code":"sales","params":{},"page_size":20}' | node scripts/sql.mjs execute` 调用已发布查询。读取 columns 和 rows，按实际 page_size 翻页。未知 code 用 list 核对。
3. 临时分析使用 query，SQL 以命名参数绑定。避免在会话中输出敏感行，按需聚合。使用 `/* if status != null */ AND status=:status /* end */` 和 `:ctx.user_id`。
4. 参照 [操作说明](references/api.md) 保存、调试、发布和回滚。只有明确授权才修改资源，超时先回查 detail、history。草稿调试不影响正式版本。发布后按 ID 与 code 比对结果。
5. export 返回任务 ID，用 progress 轮询，完成后向 download 传相同 ID 和一个新的本地文件名，例如 `node scripts/sql.mjs download report.xlsx`。核对行数，拒绝时不要换身份绕过。登录过期重新登录，权限不足核对菜单、资源及表范围。
