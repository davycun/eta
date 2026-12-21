# File · 物理文件服务

[接口](api.md) · [上传与续传](examples.md) · [业务附件集成](development.md) · [Drive](../drive/readme.md)

File 管理当前 APP 内的物理文件、上传任务和上传记录。三张内部表关闭通用 CRUD。需要个人目录和共享权限时选 Drive。业务直接保存 file_id 时，新绑定校验上传资格，后续每次访问按业务数据授权。

上传接口返回文件标识。获取内容先由业务后端签发限时地址。前端不直接向 File 提交任意 ID 索取链接，不保存链接作为永久附件标识。

Drive 上传返回 drive_id。其记录不能替代 File 直传的资格凭证，绑定时按选用的入口校验。
