# Eta SQL 工作台

将本目录的 index.html、style.css、app.mjs 和 client.mjs 部署到与 Eta 同源的静态目录，确保 .mjs 使用 JavaScript MIME。点击「连接应用」，输入 API 路径前缀（根路径留空）与当前 APP 的 Authorization。页面仅在内存中保留凭据。先核对 [接入要求](../../doc/modules/customsql/development.md)。

点击模板插入物理表名，执行即时查询。提供名称和编码后保存草稿，调试已保存版本，发布后执行。版本面板可回滚。导出采用上次执行条件，发布版以提交导出时的版本为准。运行 npm test 验证客户端。
