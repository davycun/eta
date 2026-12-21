---
name: eta-file
description: 在前端集成 Eta File 普通上传、分片续传、业务附件绑定与受控下载，使用 /file/upload 系列接口。
---

# File 接入

先确认前端保存 file_id 还是 drive_id。仅直接引用 File 时使用本技能。复用当前用户登录态，开发凭据不要进入前端。读取[请求和响应](references/api.md)，参考[上传实现](references/examples.md)。

按计划分支上传，记录 APP、用户、摘要及任务 ID。成功只向业务提交 file_id。访问时调用业务接口取得临时地址，不通过 File 自行索取签名。不要记录完整链接或向第三方存储附加登录头。验证断点、过期、重复完成和未授权访问。

Drive 返回的 drive_id 和任务只用于 Drive。业务绑定的上传记录不会赋予 File 直传复用资格。
