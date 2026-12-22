# 文件与对象存储

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

应用设置决定存储平台。前端先请求预签名，再把文件传到返回的地址。POST 预签名请求体和 result 都是数组。file_name 包含表名和路径，每批最多 100 项，expires 默认 900 秒。

## 为附件申请上传地址

`POST /storage/pre_sign/upload`

file 是用户选择的 File。按存储平台要求匹配上传方法和签名头。只在上传成功后保存文件路径，预签名地址可能过期。

```js
const [upload] = await api("/storage/pre_sign/upload", [
  { file_name: "d_inspection/photo.jpg", expires: 900 }
])
// 适用于部署方采用 PUT 上传的预签名地址
const response = await fetch(upload.pre_signed_url, { method: "PUT", body: file })
if (!response.ok) throw new Error("附件上传失败")
const savedPath = upload.file_path
```

## 下载附件

`POST /storage/pre_sign/download`

storedObjectName 是含表名的已存对象名。使用实际存储路径，注意平台追加的时间字段。单个下载可通过 redirect 请求重定向。

```js
const [download] = await api("/storage/pre_sign/download", [
  { file_name: storedObjectName }
])
location.assign(download.pre_signed_url)
```

## 列出对象

`GET /storage/list_objects`

按前缀列出，区分目录和文件。删除接口 POST /storage/delete_objects 接收 keys 数组，返回每项 key 和 deleted。

```js
const objects = await api("/storage/list_objects?prefix=" +
  encodeURIComponent("d_inspection/"), undefined, "GET")
```

## 联调要点

先检查存储配置、文件类型白名单与批量大小。公共下载接口 /storage/public/pre_sign/download 还要求设置公共目录。跨域直传时由存储平台允许前端来源。

## Go 服务端使用多实例

原有 HTTP 接口使用顶层 platform、root_folder 等配置。新服务可在同一份 setting 中增加 default_code 和 instances。下面是保留原 HTTP 存储并单独配置两个本地实例的示例。

```json
{
  "platform": "local",
  "root_folder": "/data/eta/app1/legacy",
  "forward_path": "/eta",
  "default_code": "primary",
  "instances": {
    "primary": {"driver": "local", "config": {"root_folder": "/data/eta/app1/primary"}},
    "archive": {"driver": "local", "config": {"root_folder": "/data/eta/app1/archive"}}
  }
}
```

上传时记录 ResolveStorage 返回的实际编码和对象相对键。读取时使用记录中的编码。以下示例在已有 APP 数据库连接的 Go 服务中调用，ctx 为标准 context.Context，src 为 io.Reader，size 为准确字节数。

```go
cfg, ok := setting.GetStorageConfig(appDB)
if !ok {
    return errors.New("无法加载存储配置")
}
code, driver, err := cfg.ResolveStorage("")
if err != nil {
    return err
}
if err := driver.Put(ctx, key, src, size); err != nil {
    return err
}
// 将 code 和 key 保存在业务记录中。这里演示按相同编码取回对象。
_, reader, err := cfg.ResolveStorage(code)
if err != nil {
    return err
}
body, err := reader.Open(ctx, key)
if err != nil {
    return err
}
defer body.Close()
_, err = io.Copy(dst, body)
return err
```

仅有原配置时，实例编码为 default。切换默认存储时保留所有历史编码对应的空间。未知编码会报错。每个 APP 应独立分配存储空间。远端实例的凭据引用、第三方工厂和临时磁盘要求见[存储设计](../../../specs/file/storage.md)。

## 源码入口

[storage/init.go](../../../pkg/module/storage/init.go) · [storage/controller.go](../../../pkg/module/storage/controller.go) · [storage/entity.go](../../../pkg/common/storage/entity.go)

## 对象存储驱动

MinIO 和 Silo 使用 `driver: "minio"`，由 minio-go/v7 访问。阿里云 OSS 使用 `driver: "aliyun_oss"`，由 alibabacloud-oss-go-sdk-v2 访问。旧配置的 s3 名称仅作兼容入口，通过 platform 选择原生 SDK。显式驱动名和 platform 必须一致。

使用存储服务端点，另传 bucket 和 region。OSS 标准端点如 oss-cn-hangzhou.aliyuncs.com 默认使用 HTTPS，可推导区域，自定义端点请显式指定区域。应用使用 Driver 和 ReadPresigner 接口。旧的 AWS 专用 Go 导出项 S3Client 和 S3Presigner 已移除。
