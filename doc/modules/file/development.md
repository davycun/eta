# Go 业务服务接入

[模块首页](readme.md) · [实现与配置](../../../specs/file/api.md) · [授权测试](../../../pkg/module/file/http_test.go)

合同提交前，服务端按当前 APP 读取原记录，验证合同写权限，计算附件差集。对新增的物理 ID 使用以下检查。

```go
if err := file.CheckUploadPermission(c, addedIDs); err != nil {
    return err
}
```

此检查基于当前用户上传记录。预览或下载时重新校验合同访问权和附件归属，从已核验的合同附件取物理 ID。

```go
return file.IssueAccessURL(c, attachment.FileID, file.Download, file.Auto)
```

c 是登录请求的 *ctx.Context。用途为 Download 或 Preview。Auto 优先驱动直签，无法直签时使用 Proxy。Direct 要求存储支持 ReadPresigner。返回 file.Access，含 url、mode 与 expires_at 时间字符串，默认 300 秒，可分别配置。禁止向前端暴露裸签发函数或完整存储路径。Proxy 使用 Redis 保存临时凭证。业务仅保存 ID，签发失败不降级成公开对象。

## 同事务绑定

需要同步建立逻辑引用时可参考 Drive。UploadBound、InitUploadBound、CompleteUploadBound 的末参为 file.Binding，签名为 func(tx *gorm.DB, fileID string) error。只用传入的 tx 完成业务写入，校验失败返回错误并回滚。初始化仅在秒传命中时执行回调，已完成任务重试不会再次绑定。通过此回调生成的上传记录标记为 business_bound，不赋予 File 直传秒传或绑定资格。
