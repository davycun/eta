# 接口路径索引

[文档首页](readme.md) · [请求与响应](client.md) · [查询参数](api.md)

[通用契约](api/readme.md) · [Drive 专用接口](modules/drive/api.md) · [File 上传及读取](modules/file/api.md) · [SQL 报表 /sql](modules/customsql/api.md)

## 实体路由

按 URL 前缀查找。默认使用 POST，例如 /dict 加 /query 得到 /dict/query。静态实体的注册名可用于组合事务。/data/:code 的 :code 要换成实际模板编码，事务中也使用该编码。

| 前缀 | 实体注册名 | 对应章节 |
| --- | --- | --- |
| `/app` | `eta_app` | [应用与成员](modules/app/readme.md) |
| `/auth2role` | `eta_auth2role` | [数据权限与资源授权](modules/authorize/readme.md) |
| `/data/:code` | `eta_data` | [动态数据与巡检记录](modules/data/readme.md) |
| `/department` | `eta_department` | [部门与组织树](modules/dept/readme.md) |
| `/department_history` | `eta_department_history` | [部门与组织树](modules/dept/readme.md) |
| `/dict` | `eta_dict` | [数据字典](modules/dict/examples.md) |
| `/menu` | `eta_menu` | [菜单、页面与功能点](modules/menu/readme.md) |
| `/optlog` | `eta_optlog` | [操作日志](modules/optlog/readme.md) |
| `/permission` | `eta_permission` | [数据权限与资源授权](modules/authorize/readme.md) |
| `/publish` | `eta_publish` | [变更订阅与推送记录](modules/subscribe/readme.md) |
| `/role` | `eta_role` | [角色与用户关系](modules/role/readme.md) |
| `/setting` | `eta_setting` | [应用设置](modules/setting/readme.md) |
| `/sms_target` | `eta_sms_target` | [业务短信与发送记录](modules/sms/readme.md) |
| `/sms_task` | `eta_sms_task` | [业务短信与发送记录](modules/sms/readme.md) |
| `/subscriber` | `eta_subscriber` | [变更订阅与推送记录](modules/subscribe/readme.md) |
| `/task` | `eta_task` | [任务记录与导入导出边界](modules/task/readme.md) |
| `/template` | `eta_template` | [模板定义接口](modules/template/api.md) |
| `/template_history` | `eta_template_history` | [模板历史路由限制](modules/template/api.md#异常与边界) |
| `/user` | `eta_user` | [用户与个人中心](modules/user/readme.md) |
| `/user2app` | `eta_user2app` | [应用与成员](modules/app/readme.md) |
| `/user2dept` | `eta_user2dept` | [部门与组织树](modules/dept/readme.md) |
| `/user2role` | `eta_user2role` | [角色与用户关系](modules/role/readme.md) |
| `/userkey` | `eta_user_key` | [服务端身份管理，普通页面无需调用](modules/login/readme.md) |

/task 和 /template_history 当前使用受限方法注册分支，请先阅读[实现限制](modules/task/readme.md)。/userkey 由服务端管理，前端使用[用户登录](modules/login/readme.md)获取会话。

## 专用接口

下表列出独立注册的常用接口。除特别标记外，路径完整可用，动态参数需替换。具体可用性取决于应用配置、授权和模块初始化。

| 方法 | 路径 | 文档 |
| --- | --- | --- |
| GET | `/health` | [前端接入与错误处理](client.md) |
| POST | `/app/migrate` | [应用迁移与数据库归属](modules/migration/readme.md) |
| GET | `/authorize/check` | [数据权限与资源授权](modules/authorize/readme.md) |
| POST | `/cache/scan`、`/cache/set`、`/cache/del` | [缓存管理](modules/cache/readme.md) |
| GET | `/cache/detail/:key` | [缓存管理](modules/cache/readme.md) |
| POST | `/captcha/image_code`、`/captcha/sms_code` | [图形验证码与短信登录](modules/captcha/readme.md) |
| POST | `/department/list` | [部门与组织树](modules/dept/readme.md) |
| POST | `/dict/list`、`/dict/tree_delete` | [数据字典](modules/dict/examples.md) |
| 跟随上游 | `/forward/:vendor/*path` | [外部接口转发](modules/forward/readme.md) |
| POST | `/id_name` | [批量解析名称](modules/namer/readme.md) |
| POST | `/integration/transaction` | [组合事务](modules/integration/readme.md) |
| POST | `/menu/list`、`/menu/my_menu` | [菜单、页面与功能点](modules/menu/readme.md) |
| POST | `/oauth2/login`、`/oauth2/logout` | [登录与会话](modules/login/readme.md) |
| POST | `/oauth2/login_by_code` | [第三方登录](modules/third/readme.md) |
| GET | `/oauth2/token_renewal`、`/oauth2/access_token` | [登录与会话](modules/login/readme.md) |
| POST | `/reload/db2es` | [数据库到 Elasticsearch 的同步](modules/reload/readme.md) |
| GET、POST | `/security/public_key`、`/crypto/public_key` | [传输加密接口](modules/security/readme.md) |
| POST | `/security/update_transfer_key` | [传输加密接口](modules/security/readme.md) |
| POST | `/sms/send_verify_code` | [业务短信与发送记录](modules/sms/readme.md) |
| POST | `/storage/pre_sign/upload`、`/storage/delete_objects` | [文件与对象存储](modules/storage/readme.md) |
| GET、POST | `/storage/pre_sign/download`、`/storage/public/pre_sign/download` | [文件与对象存储](modules/storage/readme.md) |
| GET | `/storage/list_objects` | [文件与对象存储](modules/storage/readme.md) |
| POST | `/user/list`、`/user/current`、`/user/set_current_dept` | [用户与个人中心](modules/user/readme.md) |
| POST | `/user/change_passwd`、`/user/change_phone`、`/user/reset_password` | [用户与个人中心](modules/user/readme.md) |
| GET（可选） | `/ws/push` | [WebSocket 消息（可选）](modules/ws/readme.md) |

文件直传使用预签名返回的地址。业务代码无需手工拼接存储服务的上传下载路径。

来源见[实体清单](../pkg/eta/datin/entity_config.go)、[通用路由](../pkg/core/controller/registry.go)和[模块入口](../pkg/module/init.go)。
