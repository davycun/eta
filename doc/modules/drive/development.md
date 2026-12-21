# 业务附件集成

[Drive](readme.md) · [File](../file/readme.md) · [集成测试](../../../pkg/module/file/http_test.go)

使用当前登录请求的 *ctx.Context。绑定时先校验业务写权限，再对新增的逻辑 ID 调用 drive.CheckFilePermission。空选择不要调用该函数。只保存已核验的 drive_id。后续访问必须从当前 APP 的业务记录查出附件，核实归属与用途。

```go
// 仅在合同服务已核验附件归属、当前用户和下载权限之后调用
func issueContractDownload(c *ctx.Context, savedDriveID string) (file.Access, error) {
    return drive.IssueAccessURL(c, savedDriveID, file.Download, file.Auto)
}
```

该内部签发函数不重复校验 Drive 权限，禁止将其直接包装为接受任意 drive_id 的路由。来自 Drive 页面时须先按 Drive 规则校验。合同直接保存 file_id 时参照 [File 集成](../file/development.md)。业务自行审计，禁止记录完整 URL。

目录与授权的 Go 示例见[服务端查询](../../../specs/drive/api.md#服务端目录查询)和[授权维护](../../../specs/drive/api.md#服务端授权与撤权)。调用方可用 errors.Is 区分 drive.ErrInvalid、drive.ErrDenied 和 drive.ErrConflict。

## 上传事务和升级

上线前对每个 APP 执行实体迁移，增加 t_drive.upload_task_id 可空唯一索引和 t_file_upload_record.business_bound 非空布尔列，历史记录默认 false。File 负责流式存储和去重，Drive 在 UploadBound、InitUploadBound 或 CompleteUploadBound 的事务回调中重新检查目标目录和秒传来源，锁定目录后分配名称并写入逻辑记录。分片任务通过 upload_task_id 找回已提交结果。任务过期清理不删除逻辑文件。

Drive 上传记录的 business_bound 为 true，不能用来通过 File 直传绑定检查。已有的独立直传资格不受影响。管理员访问使用日志记录逻辑 ID，业务日志不应保存 token 或签名 URL。

## 合同附件的生命周期

[模拟合同测试](../../../pkg/module/file/contract_test.go)使用两个普通用户、真实 Drive HTTP 和 File 取流。合同权限和关联表由测试内的 Go 服务模拟。后端按 APP、合同权限和附件归属查出已保存的 ID，再调用对应签发函数。禁止将失败请求切换到其他入口重试。

Drive 删除不会检查合同。仅保存 drive_id 的合同在原记录删除后无法重新签发，合同页面应显示附件失效。需要独立生命周期时可走 File 直传并保存已校验的 file_id。已有副本有独立 ID，不会自动替换原合同引用。
