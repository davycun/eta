# 业务附件集成

[Drive](readme.md) · [File](../file/readme.md) · [HTTP 参考](api.md) · [上传测试](../../../pkg/module/file/drive_test.go)

## 接入前准备

在 Eta 应用中启用 Drive、File 及授权模块，完成当前 APP 的实体迁移。为 File 配置私有存储实例和默认编码，代理签发依赖 Redis。控制器通过登录上下文取得当前用户和 APP。目录树保存在 t_drive，parent_id 表示父子关系，文件行通过 file_id 指向物理内容。内置专用路由负责鉴权，不要另行开放通用写接口。

示例使用 github.com/davycun/eta 下的 pkg/common/ctx、pkg/module/drive 和 pkg/module/file。下游服务可以直接查询当前用户的目录并创建子目录。仅在用户明确请求新建时调用，重复创建会自动编号。

```go
func createContractFolder(c *ctx.Context) (drive.Drive, error) {
    home, err := drive.List(c, drive.Query{View: drive.Personal})
    if err != nil {
        return drive.Drive{}, err
    }
    return drive.CreateFolder(c, home.ParentID, "合同")
}
```

## 校验新增附件

使用当前登录请求的 *ctx.Context。绑定时先校验业务写权限，再对新增的逻辑 ID 调用 drive.CheckFilePermission。空选择不要调用该函数。只保存已核验的 drive_id。后续访问必须从当前 APP 的业务记录查出附件，核实归属与用途。

```go
// 在合同写权限校验通过后，只检查本次新增的 ID。
func validateAttachments(c *ctx.Context, added []string) error {
    if len(added) == 0 {
        return nil
    }
    return drive.CheckFilePermission(c, added)
}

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

## 权限与事务边界

- Drive 页面的 access 会检查当前 APP 的逻辑文件、Read、Usage 和数据范围。假设用户 201 没有文件 103 的权限，但有已绑定该文件的合同权限，合同服务可从合同记录取出 "103" 调用 issueContractDownload。撤销合同权限后，即使用户仍有 Drive 访问权，合同服务也必须拒绝请求。
- 目录查询按当前视图过滤、计数和分页。授权通过 drive.Grant 和 drive.Revoke 维护，更新、删除使用查询所得版本。errors.Is(err, drive.ErrNotEmpty) 表示须由用户明确确认递归。版本冲突先重新查询，不能重用旧版本。
- 复制只新增逻辑记录。删除事务检查整批及递归子项，清除逻辑记录和直接授权，提交后失效授权缓存。合同保存和 Drive 删除没有跨模块事务保障。业务需要对失效附件提供重新选择入口。
- 扩展存储驱动通过 File 下层的 Storage 注册机制完成，保留历史实例编码。前端只依赖逻辑 ID 和业务授权入口。参考[存储设计](../../../specs/file/storage.md)。

## 上传失败审计

管理员通过 Drive 完成普通上传、秒传或分片合并时，逻辑记录和成功审计随 File 事务一起提交。若后续上传记录写入失败，两者一起回滚。Drive 在上传请求处理结束后，对已通过登录校验并返回错误状态的管理员请求单独记录 drive.upload 失败事件。目标取当前 APP 已查到的逻辑 ID，尚未解析目标时记为 drive。该专用审计不保存文件名、请求体、令牌或链接。

失败事件描述本次请求的结果。遇到提交结果未知的 503，不能只靠失败事件推断数据已回滚，应查询任务或目录。分片合并回滚后，已确认且未过期的分片可继续使用。审计库自身不可写时，服务端仅记录错误类型，不改变原请求的错误响应。
