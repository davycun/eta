# Drive · 专用接口样板

[原理和前端场景](examples.md) · [HTTP 参考](api.md) · [Go 集成](development.md) · [权限矩阵](../../../specs/drive/permissions.md)

t_drive 管理逻辑记录，File 管理物理内容。多个逻辑记录可以指向同一物理文件，各自计算授权。Drive 禁用通用 CRUD，专用控制器不接受通用查询任意条件或物理文件 ID。个人根目录首次进入时创建，团队根目录由 APP 管理员创建。普通用户的权限来自本人、角色和部门授权，沿父链累加，遇到关闭继承的节点时计入该节点并停止。
