# Template 权限现状与决议

[需求入口](readme.md) · [验收](tasks.md) · [现有 API](../../../doc/modules/template/api.md)

## 需要区分的三种操作

| 需求 | 入口 | 影响 |
| --- | --- | --- |
| 维护表结构 | /template 下的 create、update、update_by_filters、delete、delete_by_filters | 可创建表、修改列、状态、索引或重命名整表 |
| 读取定义 | /template 下的 query、detail、count、aggregate、partition | 涉及模板目录、字段、索引及表配置。列表和统计也需确定可见范围 |
| 操作业务记录 | /data/{code} | 使用目标 APP 的已就绪模板和业务数据权限。无需向客户端下发整份定义 |

例如开发人员在开发环境建立巡检表，巡检员只提交二号泵的结果。业务页面已经知道 code 和字段时，可以直接使用动态数据接口。若客户端运行时根据模板渲染表单，限制读取前要确定它实际需要哪些字段。

## 现有行为

以下为基线源码观察。默认 APP 中普通成员的实测范围见[验收记录](tasks.md)。

1. [认证](../../../pkg/module/authorize/authorize.go)按登录会话加载 APP 和用户，管理员身份取自当前应用。不能用另一应用的管理员身份作出授权判断。
2. [默认 URI](../../../pkg/eta/datin/setting.go)将 /template/.* 列入菜单授权忽略范围。[配置合并](../../../pkg/module/setting/config_uri.go)会合并数据库与默认列表。[菜单鉴权](../../../pkg/module/menu/menu_srv/auth.go)对忽略项提前返回，未配置菜单时也允许继续处理。
3. [通用过滤](../../../pkg/eta/plugin/plugin_auth/auth.go)也使用 URI 忽略配置。[模板回调](../../../pkg/module/template/template_srv/service_callback.go)负责校验和表结构操作。要落实明确的管理权限，需要核对实际操作的实体及身份，不能只依赖菜单配置。
4. [组合事务](../../../pkg/module/integration/controller.go)逐项解析实体和操作。应让相同的模板操作遵循同一策略，并明确拒绝时整批的结果。模板历史入口受通用注册分支限制，本需求不将其视作已可用接口。

## 已确认的范围

继续沿用当前策略。保留普通成员在业务流程中创建和读取模板的能力，不新增管理员校验、角色规则或精简定义接口。不调整组合事务行为。开发工具使用初始化账号只是接入示例。
