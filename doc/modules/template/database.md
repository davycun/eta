# 模板权限数据与升级

当前 APP 的 t_template 增加 type，取值 private、public。默认 private，空值按 private 处理。历史表随嵌入定义迁移。沿用 creator_id 和现有授权表，不批量创建授权。上线前在测试 APP 重复迁移并核对存量表、模板创建者及依赖账号。

- 模板授权在 r_auth2role 中使用 from_table 和 auth_table 均为 t_template，from_id 指向模板 ID。to_table 和 to_id 指向用户、角色或部门。auth_type 按位合并。
- 业务规则由 t_permission 提供，r_auth2role 的 from_table 为 t_permission，from_id 为权限 ID，auth_table 为实际物理表名。读、改、删、新增分开匹配。未配置的操作默认允许，已配置但主体未匹配的操作拒绝。
- 升级前为仍需访问的用户或服务账号补授 Read。只限制查询仍允许改删其他人的记录，保护写入需同时配置 Edit 和 Delete。撤销最后一条操作规则会恢复默认权限。

升级时先用管理账号对目标 APP 执行 POST /app/migrate，传入目标 app_ids 数组和 dbs 数组，dbs 仅含 db。核对 t_template.type 和 t_template_history.h_type 后恢复服务。新建模板不能认领已有物理表。

例如创建者向用户授予模板 Read，通过 POST /auth2role/create 提交以下数据。ID 均为示意值。

```json
{"data":[{"from_table":"t_template","auth_table":"t_template","from_id":"10001","to_table":"t_user","to_id":"20001","auth_type":1}]}
```

要限制本人查询，给 t_permission 配置 tb_name 为 d_tmp，filters 使用下列条件。再以该规则的 ID 为 from_id，from_table 为 t_permission、auth_table 为 d_tmp、auth_type 为 1 关联到目标用户或角色。未关联的规则本身不生效。

```json
[{"column":"creator_id","operator":"=","value":"$current_user_id"}]
```
