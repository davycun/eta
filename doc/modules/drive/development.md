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
