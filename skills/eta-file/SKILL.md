---
name: eta-file
description: 在前端集成 Eta File 普通上传、分片续传、业务附件绑定与受控下载，使用 /file/upload 系列接口。
---

# File 接入

先确认前端保存 file_id 还是 drive_id。仅直接引用 File 时使用本技能。复用当前用户登录态，开发凭据不要进入前端。读取[七个接口的参数、响应、错误码和 curl 示例](references/api.md)，参考[上传实现](references/examples.md)。

先看[分步上传指南](references/readme.md)。明确小于等于普通上传阈值时，直接 POST /file/upload?name=文件名，正文发送原始字节。需要秒传或分片时依次执行以下步骤。

1. 计算整文件 SHA-256，向 /file/upload/init 提交 name、size、sha256。
2. reused 取 file_id 结束。ordinary 发完整文件。multipart 先按 APP、用户、文件和摘要保存 task_id。
3. 从 1 开始按 part_size 切片，向 /file/upload/part 提交 task_id、part_number 查询参数和分片字节。续传先 POST /file/upload/progress，跳过 received 中的片号。
4. [查询进度](references/api.md#查询上传进度)返回任务计划，completed 时已有 file_id，直接结束。全部片成功后 POST /file/upload/complete。progress 或 complete 返回 file_id 后清除本地任务。

成功只向业务提交 file_id。访问时调用业务接口取得临时地址，不通过 File 自行索取签名。不要记录完整链接或向第三方存储附加登录头。验证断点、过期、重复完成和未授权访问。

Drive 返回的 drive_id 和任务只用于 Drive。业务绑定的上传记录不会赋予 File 直传复用资格。
