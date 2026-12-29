# 自定义 SQL

适用于 PostgreSQL 应用。启用或关闭 CGO 均提供全部 17 个操作。单表操作优先使用通用接口。多表只读报表可直接查询，或保存为按 ID 或 code 执行的预定义查询。

1. 先核对[服务端接入条件](development.md)，通过 Eta 登录获取当前 APP 的 Authorization。升级原本关闭 CGO 的服务时，先检查新增的 /sql 路由、APP 迁移和菜单授权。
2. POST /sql/tables 查看允许访问的物理表与字段。假设存在 d_sales 和 amount，先通过 [即时查询](examples.md) 验证少量数据。
3. 使用 [save、debug、publish](api.md) 依次保存草稿、调试、发布。首次发布返回 version 1。对同一 code 调用 execute 检查结果。变更超时先查看 history，避免重复发布。
4. 导出时按同一条件提交 export，取得任务 ID，轮询 progress，完成后 download。不要把分页预览当成整份报表。

SQL 授权控制可访问的表，不追加行级过滤。拥有即时查询权限的人可以读取获授权表的全部业务行。只需消费固定报表时仅授予查询定义的 Usage 和必要菜单操作。

本地已验证 APP 重复迁移、17 个 HTTP 操作、PostgreSQL 查询、版本、缓存和工作簿。Template 的真实授权函数尚待联调，工作台浏览器验证使用模拟接口。

## 按任务查阅

- 开发报表先看[业务示例](examples.md)，再按[接口参考](api.md)核对参数。
- 部署前看[接入和迁移](development.md)，维护框架时查阅[技术设计](design.md)和[数据库设计](database.md)。
- 无法看到表时，检查登录 APP、模板就绪状态、物理名是否唯一及 Read 授权。可以执行却无法查看源码时，核对 Read 与 Usage 的区别。
- 结果未更新时，先核对发布版本和 cache_ttl。试改草稿用 debug，正式调用用 execute。执行失败不要自动改用权限范围更大的即时查询。
