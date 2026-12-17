# 文件与对象存储

[文档首页](guide.md) · [前端接入](client.md) · [通用接口](api.md)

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

## 源码入口

[storage/init.go](../pkg/module/storage/init.go) · [storage/controller.go](../pkg/module/storage/controller.go) · [storage/entity.go](../pkg/common/storage/entity.go)
