# 身份、授权、配置与业务附件

## 身份认证与权限

- [Auth 中间件](../../../../pkg/eta/middleware/auth.go)建立身份及 APP 上下文。
- [authorize](../../../../pkg/module/authorize) 和 [AuthFilter](../../../../pkg/eta/plugin/plugin_auth/auth.go) 提供授权关系及数据过滤。
- 新增专用接口时核实其实际执行路径，验证无权限、管理员和跨 APP 场景。

## 配置管理

- 配置优先复用 [setting](../../../../pkg/module/setting/config.go)。
- 检查默认配置注册 `pkg/eta/datin/setting.go`、APP 范围、旧配置解析、配置更新后的缓存失效。
- 公共扩展点应允许依赖方在自己的项目中接入实现。

## 敏感信息

- 仓库、示例、日志和测试输出避免包含真实密码、密钥、登录凭据或完整签名 URL。
- 使用占位符和本地配置，勿提交 `config_local.yml`。
- 前端静态配置对访问者可见，不得在其中存放秘密信息。

## 文件及附件

- 附件上传统一使用 [File 上传接口](../../../../specs/file/api.md#file-上传接口) 或 Drive 上传接口。
- 新增、替换或批量绑定时，业务服务端先校验目标写权限，再对新增的 file_id 调用 `file.CheckUploadPermission`，对 drive_id 校验 Drive 来源使用资格。
- 已有附件的读取独立按业务授权。

## 文件访问授权

- [文件访问授权](../../../../specs/file/design.md#业务授权)由受理预览或下载请求的业务接口负责。
- 按当前 APP、业务记录、附件归属和用途鉴权后，从可信关联读取 `drive_id` 或 `file_id`，调用相应的内部 Go 签发函数。
- 不同业务入口独立授权。
- 禁止把内部签发函数直接发布为按任意 ID 获取 URL 的接口。
