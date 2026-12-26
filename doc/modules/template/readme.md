# Template 动态建表指南

要给设备巡检页保存数据，先决定谁管理表结构。开发者或受授权的 AI 在目标 APP 中用 `/template` 定义表。巡检员登录后只需用 `/data/inspection` 填报和查询。已有固定实体时先看[模块目录](../../readme.md)。涉及预约冲突、审批、跨表事务等业务约束时，需由服务端另行实现。

| 我想做什么 | 从哪里开始 | 完成标志 |
| --- | --- | --- |
| [复用已有表](#查找巡检表) | POST /template/query | 找到唯一匹配的可用定义 |
| [第一次建表](#创建巡检表) | POST /template/create | 回查字段并成功读取数据页 |
| [让 AI 记住表](#登记与复用) | 核对服务、APP 和 code | 后续功能能找到同一份登记 |
| [开发列表和编辑页](#交付业务页面) | POST /data/inspection/query | 普通用户能按权限保存、刷新 |
| [修改表结构](development.md#变更已有表) | 读取完整定义 | 已有数据和旧客户端兼容 |

[接口与字段](api.md) · [前端代码](examples.md) · [Go 集成](development.md) · [实体专题](entity.md) · [动态数据专题](dynamic-api.md)

## 谁可以建表

APP 成员可创建模板，创建者默认拥有 Admin。其他成员需显式授予模板 Read 才能查到定义或使用业务表。参见[权限设计](design.md)、[升级步骤](database.md)和[公开填写](api.md#访问范围)。下面以开发者预建巡检表为例。业务也可以让普通成员在自己的登录会话中主动创建模板，具体取决于目标 APP 的[权限配置](development.md#权限与数据归属)。

在默认测试 APP 中，普通成员能通过 `/template/create` 创建设备清单表，按 code 回查定义，再通过 `/data/{code}/create` 写入记录。授权前查询不到定义也可能是权限不足，先向创建者核实，避免重复建表。

## 准备环境

1. 确认 Eta API 基址，包含反向代理前缀。下文路径都追加在基址之后。切换环境或 APP 后重新核对模板。
2. 开发初始化用有模板管理权限的账号。按[认证说明](../../api/authentication.md)登录，POST 请求带 `Content-Type: application/json` 和原样的 `Authorization`。开发密码和令牌不进入前端、配置文件或登记文件。
3. 先读前端项目的 `.eta/tables/`、现有请求和业务类型。下面用命名空间 demo、模板编码 inspection、两列 device_name 和 outcome 演示。生产环境用实际返回值。

## 查找巡检表

1. 不知道编码时，用 `POST /template/query` 提交以下请求。按 total 翻完相关页面，比较业务含义、字段和数据归属。已知登记编码可直接做第 2 步。

```json
{"columns":["id","namespace","code","title","status"],"filters":[{"column":"namespace","operator":"=","value":"demo"}],"page_num":1,"page_size":50,"auto_count":true}
```

2. 对候选 code 再发一次 `POST /template/query`。code 在当前模板表内唯一，改 namespace 不能避免重名。

```json
{"filters":[{"column":"code","operator":"=","value":"inspection"}],"columns":["id","updated_at","namespace","code","title","status","table"],"page_num":1,"page_size":2,"auto_count":true}
```

3. 检查 HTTP 和 success，再看 result.data。唯一匹配且 status 为 ready，字段名、类型、必填规则和关键索引都符合需求时，直接[验证并登记](#登记与复用)。有记录但不兼容、已禁用、登记丢失或结果不明确时停止写入，找维护者核实。
4. 只有明确返回空数组、已核实管理账号能看到目标范围、也没有相同业务的其他编码时，才在获准的开发 APP 建表。普通用户查不到记录不能作为建表依据。

## 创建巡检表

1. 选稳定编码，建议小写字母开头，只用小写字母、数字和下划线。保留原始编码，device 和 d_device 是不同的表，详见[编码解析规则](api.md#编码解析规则)。确保物理表名未被占用。
2. 向 `POST /template/create` 提交一个定义。通用接口的 data 是数组。以下三个值用途不同，title 展示给用户，code 决定数据路径，字段 name 决定请求键。

```json
{
  "data": [{
    "namespace": "demo", "code": "inspection", "title": "设备巡检", "status": "ready",
    "table": {"fields": [
      {"name":"device_name","title":"设备名称","type":"string","comment":"设备显示名称","binding_tag":"required"},
      {"name":"outcome","title":"巡检结果","type":"string","comment":"巡检结果编码"}
    ]}
  }]
}
```

3. 期望 result.rows_affected 为 1。重复上面的精确查询，以服务端返回的 code、id 和 table 为准。创建超时或报重名时先回查。回查仍不确定时核实 APP、权限和数据库状态，避免重复提交。

## 登记与复用

1. 用返回的 code 构造 `POST /data/inspection/query`，发送 `{"columns":["id","updated_at"],"page_num":1,"page_size":1}`。成功返回空数组也表示可读。管理账号能读不代表业务用户有权限。
2. 在项目根目录记录用途、环境与 APP 标识、模板 ID、实际 code 和完整业务字段约束。模板 ID 用于管理定义，记录 ID 用于编辑某次巡检。环境变更时重新发现和核对，不能复用旧令牌。
3. 使用 [eta-template](../../../skills/eta-template/SKILL.md) 时，设置 SKILL 为已安装技能的绝对路径，开发账号通过环境变量传入。将上方 data[0] 作为计划文件的 definition，外层另有 key 为 inspections、purpose 为设备巡检的两个字段。已存在用 adopt，确认缺表时才用 apply，二者选一个。脚本先登记定义再探测数据读取，探测失败时保留登记，修复权限后 verify。

```sh
node "$SKILL/scripts/provision.mjs" discover '*' 1
node "$SKILL/scripts/provision.mjs" describe inspection
# 已有表时执行
node "$SKILL/scripts/provision.mjs" adopt inspection.plan.json
# 后续开发执行
node "$SKILL/scripts/provision.mjs" verify inspections
```

新建时用 `node "$SKILL/scripts/provision.mjs" apply inspection.plan.json` 替代 adopt。先设置已核实的 ETA_APP_ID。脚本生成 `.eta/tables/inspections.json`，真实环境登记保留在本地。不要把用户提交的记录或含敏感配置的整个模板响应复制进去。

## 交付业务页面

1. 每位用户自行登录。使用已核实的 code 和业务字段白名单，业务页面无需访问管理接口。
2. 调用 `POST /data/inspection/create`，传 `{"data":[{"device_name":"二号泵","outcome":"issue"}]}`。保存后刷新列表，从 result.data 中读取字符串 id 和数值 updated_at。
3. 用设备名和结果过滤，核对详情、编辑后刷新版本。详见[可运行示例](examples.md)。结果编码 ok 和 issue 是本例业务约定，模板的 string 字段不会自动校验字典。
4. 用实际业务角色复测允许和拒绝的操作。若需撤销一条填报，只删除那条业务记录。调用 /template/delete 会影响整张表。
