# 自定义 SQL HTTP API 参考

[操作指南](readme.md) · [浏览器代码](examples.md) · [Go 集成](development.md) · [OpenAPI 3.0.3](../../../openapi/openapi.json)

| 目标 | 接口 | 成功后看什么 |
| --- | --- | --- |
| 确认报表可用的物理表与列 | [POST /sql/tables](#浏览模板表) | 按 name 选表，再核对 fields |
| 试跑带参数的销售汇总 | [POST /sql/query](#即时查询) | 按 columns 解释 rows |
| 新建、改名或移动目录 | [POST /sql/folder](#创建或移动目录) | 保存目录 id 作为 parent |
| 保存可编辑的查询定义 | [POST /sql/save](#保存完整草稿) | 保存 id，version 为 0 时尚未发布 |
| 验证未发布的修改 | [POST /sql/debug](#调试已存草稿) | 核对预览数据再发布 |
| 让当前草稿正式生效 | [POST /sql/publish](#发布草稿) | 记录新 version |
| 为报表选择器加载目录和定义 | [POST /sql/list](#浏览目录和查询) | 用 parent 组树，保存查询 id 或 code |
| 打开草稿编辑器 | [POST /sql/detail](#读取草稿) | 读取 draft，保留 code |
| 按编码或 ID 获取线上报表 | [POST /sql/execute](#执行发布版) | 核对分页值与 total |
| 核对发布内容和回滚来源 | [POST /sql/history](#查看发布记录) | 选择 version，保留 query_id |
| 恢复历史执行内容 | [POST /sql/rollback](#从历史版本发布) | 确认产生了更大的 version |
| 导出即时查询或已发布报表 | [POST /sql/export](#提交报表导出) | 用任务 id 查询进度 |
| 等待导出任务完成 | [POST /sql/progress](#查看本人任务) | 仅已完成时下载 |
| 保存生成的工作簿 | [POST /sql/download](#下载最终文件) | 检查附件与首行列名 |
| 排查报表执行和缓存命中 | [POST /sql/logs](#检索执行日志) | 核对 action、status、ms 和 hit |
| 移除不再使用的查询定义 | [POST /sql/delete](#删除查询) | 在 list 中确认消失 |
| 清理当前用户的空目录 | [POST /sql/remove_folder](#删除空目录) | 在 list 中确认目录消失 |

## 调用约定

- 所有路径相对 Eta API 基址。curl 使用包含代理前缀、无末尾斜杠的 ETA_BASE_URL，ETA_AUTHORIZATION 为原 APP 登录凭据。启用传输加密时使用部署方客户端。示例 ID、表名和金额均已脱敏，先替换为本 APP 的值。删除和发布示例只在获授权的测试数据上运行。
- 每个操作都需要对应菜单授权。业务参数只放在单个 JSON 对象中，不使用通用 CRUD 的 data、filters。无字段时也传 {}。可选字段不用时省略。表中 null 指契约允许的输入，不能用 null 代替必填值。
- 目录 ID、查询 ID、快照 ID 和任务 ID 均为字符串。执行可用查询 ID 或 code，回滚用查询 ID 和版本号。导出任务 ID 仅在原进程有效。
- 示例以区域销售额为主线。每个调用只依赖该节列出的参数，先通过 tables 核对 d_sales 表和字段，再保存、调试和发布。读取已发布报表可直接使用 execute。

请求最多 1 MiB，SQL 文本最多 65536 字节，展开后最多绑定 4096 个值，非递归 CTE 最多 32 个。Body 必须是单个对象。列表、历史与日志是管理操作。业务 SQL 结果始终分页。保留 SQL 内部 LIMIT 后再分页，调用者需按唯一键稳定排序。total 是内部查询的行数。返回 rows 为二维数组，按 columns 的位置解释重复列名。超出 JavaScript 安全范围的整数以字符串返回。

### 条件与授权

目录仅用于归类。Read 可查源码与历史，Usage 可执行，Edit 可编辑和调试，Delete 可删除。发布和回滚分别要求独立菜单。使用者须另外持有所引用表的 Read 权限。

- `/* if region != null */ ... /* end */` 判断非空，0 和 false 均为非空。`/* if include_customer */ ... /* end */` 要求布尔值。条件最多嵌套 16 层。数组用于 `IN (:ids)`，空数组拒绝。
- 系统参数为 `:ctx.user_id`、`:ctx.app_id`、`:ctx.dept_id`、`:ctx.role_ids`、`:ctx.now`、`:ctx.today`。客户端禁止提供 ctx 或带 ctx. 前缀的参数。
- 创建者拥有定义的管理能力。其他成员使用 [RBAC](../../../doc/modules/authorize/readme.md) 资源授权。保存、发布、回滚检查所有条件展开后的表，执行和导出只查本次实际用到的表。SQL 作者控制行级数据范围。
- 执行只允许单条受限 SELECT，支持 JOIN、子查询、非递归 CTE 及受限聚合。拒绝跨 schema、写入、锁定、有副作用或无法判定的表达式。超时 30 秒，并发 8，预览数据上限 8 MiB。缓存可能滞后，版本、用户、部门、角色、参数和分页隔离。
- 导出单次最多 100000 行及 64 MiB 行 JSON。任务及文件在当前服务进程保留一小时。完成前不得下载，下载时重新鉴权。

#### 条件影响表权限的示例

```sql
SELECT s.id, s.amount
FROM d_sales AS s
/* if only_active */
JOIN d_customer AS c ON c.id = s.customer_id AND c.active = true
/* end */
ORDER BY s.id
```

| 阶段 | only_active | 需要 Read 的表 | 仅能读取销售表时 |
| --- | --- | --- | --- |
| 保存、发布或回滚 | 不传运行参数 | d_sales、d_customer | 403 |
| 执行或导出 | false | d_sales | 在其他权限满足时允许 |
| 执行或导出 | true | d_sales、d_customer | 403，即使此前已有缓存 |

## 返回模型

### 公共响应

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| code | string | 否 | 成功为 "200"，控制器失败为 HTTP 状态十进制字符串 |
| success | boolean | 失败省略 | 仅 true 表示成功 |
| message | string | 否 | 成功为 ok，失败为原因提示 |
| result | object 或 array | 失败或删除时省略 | 具体类型见各接口 G 节。下载成功直接返回文件 |

先判断 HTTP 状态，再判断 success。中间件拒绝时响应可能不同。例如控制器拒绝读取未授权表时返回 HTTP 403。

```json
{
  "code": "403",
  "message": "没有查询权限"
}
```

### 分页结果

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| columns | array&lt;string&gt; | 否 | 按查询顺序排列的列名 |
| rows | array&lt;array&gt; | 可为空数组 | 按下标与列对应，元素允许 null |
| page_num | integer | 否 | 实际页码 |
| page_size | integer | 否 | 实际页长 |
| count | boolean | 否 | 是否计数 |
| total | integer | count 为 false 时省略 | 保留原 SQL 限制后的总行数 |

### 目录与查询摘要

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| id | string | 否 | 目录或查询定义 ID |
| name | string | 否 | 显示名称 |
| parent | string | 可为空串 | 父目录 ID |
| creator_id | string | 可省略 | 创建人 |
| updated_at | integer | 可省略 | 更新时间戳，毫秒 |
| code | string | 目录省略 | 查询编码 |
| version | integer | 目录省略 | 0 表示尚未发布，正数为当前发布版本 |

实体示例保留业务字段，其他审计属性见 [BaseEntity](../../api/base-entity.md)。

### 定义内容

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| sql | string | 否 | 带条件注释的原始 SQL |
| required | array&lt;string&gt; | 空时省略 | 必需的参数名 |
| columns | array&lt;string&gt; | 空时省略 | 列说明 |
| cache_ttl | integer | 否 | 缓存有效秒数，0 关闭 |

### 版本快照

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| id | string | 否 | 快照自身 ID |
| query_id | string | 否 | 所属查询 ID |
| version | integer | 否 | 发布版本 |
| definition | object | 否 | 见[定义内容](#定义内容) |
| note | string | 可为空串 | 发布说明 |
| source | integer | 否 | 普通发布为 0，回滚时为来源版本 |
| creator_id | string | 可省略 | 发布者 |
| created_at | string | 可省略 | 发布时间 |

### 执行记录

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| id | string | 否 | 日志 ID |
| creator_id | string | 可省略 | 执行人 |
| created_at | string | 可省略 | 记录时间 |
| action | string | 否 | query、debug、execute、export、export_result 或 download |
| query_id | string | 可为空串 | 关联的查询定义 ID |
| code | string | 可为空串 | 查询编码 |
| version | integer | 否 | 发布版本，未记录时为 0 |
| ms | integer | 否 | 耗时毫秒 |
| rows | integer | 否 | 返回或导出的行数 |
| hit | boolean | 否 | 缓存是否命中 |
| status | string | 否 | ok 或脱敏的错误说明 |

<a id="tables"></a>
## 浏览模板表

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 浏览模板表 |
| 接口描述 | 确认报表可用的物理表与列 |
| 请求路径 | /sql/tables |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需本操作菜单，表可读 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

发送空 JSON 对象，不要省略请求体。

```json
{}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": [
    {
      "name": "d_sales",
      "title": "销售明细",
      "fields": [
        {
          "name": "region",
          "title": "区域",
          "type": "string"
        },
        {
          "name": "amount",
          "title": "金额",
          "type": "integer"
        }
      ]
    }
  ]
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。数组元素含 name（物理名）、title（标题）和 fields（字段数组）。每个字段的 name、title、type 分别为列名、标题和模板类型。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 请求体不是 JSON 对象 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。表可读 |
| 500 | "500" | 模板目录读取失败 | 检查 APP 和模板状态 |

### I. 业务逻辑说明

只返回当前 APP 中就绪、物理名唯一、本人创建或获得 Read 的模板。无匹配时返回空数组。列表不授予后续查询权限。

### J. 调用示例

按 name 选表，再核对 fields。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/tables" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{}'
```

<a id="query"></a>
## 即时查询

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 即时查询 |
| 接口描述 | 试跑带参数的销售汇总 |
| 请求路径 | /sql/query |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需即时查询菜单和实际引用表的 Read 权限 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

sql 必填，params 与分页可选。无需保存，不读发布版缓存。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| sql | string | 是 | 无 | 否 | 单条受限 SELECT，使用物理表名和命名参数 |
| params | object | 否 | {} | 否 | 键为参数名，值为标量或非空数组。可选条件值可为 null，禁止覆盖 ctx |
| page_num | integer | 否 | 1 | 否 | 从 1 开始，0 取默认，负数拒绝 |
| page_size | integer | 否 | 1000 | 否 | 0 取默认，负数拒绝，超过 10000 自动缩小 |
| count | boolean | 否 | false | 否 | 是否额外统计总行数 |

```json
{
  "sql": "SELECT region, sum(amount) AS revenue FROM d_sales WHERE true /* if region != null */ AND region = :region /* end */ GROUP BY region ORDER BY region",
  "params": {
    "region": "华东"
  },
  "page_size": 20,
  "count": true
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "page_num": 1,
    "page_size": 20,
    "count": true,
    "columns": [
      "region",
      "revenue"
    ],
    "rows": [
      [
        "华东",
        12600
      ]
    ],
    "total": 1
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。见[分页结果](#分页结果)。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 写入、多语句、锁或缺少参数 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。即时查询菜单和最终表权限 |
| 429 | "429" | 并发或返回数据量超限 | 缩小范围或稍后重试 |
| 500 | "500" | 查询失败或超时 | 缩小时间范围并核对列名 |

### I. 业务逻辑说明

只执行本次展开的只读语句，不保存定义。分页与计数共享快照，下一次翻页会重新获取快照。

### J. 调用示例

按 columns 解释 rows。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/query" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"sql":"SELECT region, sum(amount) AS revenue FROM d_sales WHERE true /* if region != null */ AND region = :region /* end */ GROUP BY region ORDER BY region","params":{"region":"华东"},"page_size":20,"count":true}'
```

<a id="folder"></a>
## 创建或移动目录

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 创建或移动目录 |
| 接口描述 | 新建、改名或移动目录 |
| 请求路径 | /sql/folder |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需目录菜单，修改限本人 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

name 必填。省略 id 新建，传 id 覆盖名称和父目录。parent 为空表示根目录。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 否 | 无 | 否 | 目录 ID，新建时省略，更新时必填 |
| name | string | 是 | 无 | 否 | 非空显示名称 |
| parent | string | 否 | 空串 | 否 | 上级目录 ID，根目录用空串 |

```json
{
  "name": "经营报表",
  "parent": ""
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "id": "71001",
    "name": "经营报表",
    "parent": "",
    "creator_id": "601"
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。见[目录与查询摘要](#目录与查询摘要)的目录字段。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 名称为空、上级不存在或成环 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。新建需菜单，修改限本人 |
| 500 | "500" | 目录写入失败 | 重新读取目录树后确认是否已保存 |

### I. 业务逻辑说明

省略 id 会新建目录，重复提交可能产生同名项。移动时检查祖先链，禁止成环。目录归类不授予查询权限。

### J. 调用示例

保存目录 id 作为 parent。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/folder" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"name":"经营报表","parent":""}'
```

<a id="save"></a>
## 保存完整草稿

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 保存完整草稿 |
| 接口描述 | 把试跑结果保存为可编辑的报表 |
| 请求路径 | /sql/save |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需保存菜单，修改需 Edit，校验所有分支表 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

name、code、sql 必填。可带 id、parent、required、columns、cache_ttl。更新时必须沿用 code，省略可选字段会恢复零值。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 否 | 无 | 否 | 查询定义 ID，按字符串传递，新建时省略，更新时必填 |
| code | string | 是 | 无 | 否 | APP 内唯一，英文字母或下划线开头，后续允许数字，最多 63 字符 |
| name | string | 是 | 无 | 否 | 非空显示名称 |
| parent | string | 否 | 空串 | 否 | 上级目录 ID，根目录用空串 |
| sql | string | 是 | 无 | 否 | 单条受限 SELECT，使用物理表名和命名参数 |
| required | array&lt;string&gt; | 否 | 空 | 否 | 执行时必须提供且非 null 的参数名 |
| columns | array&lt;string&gt; | 否 | 空 | 否 | 列说明，实际结果以数据库返回为准 |
| cache_ttl | integer | 否 | 0 | 否 | 缓存秒数，0 关闭，最大 86400 |

```json
{
  "code": "sales_by_region",
  "name": "区域销售额",
  "parent": "71001",
  "sql": "SELECT region, sum(amount) AS revenue FROM d_sales WHERE true /* if region != null */ AND region = :region /* end */ GROUP BY region ORDER BY region",
  "cache_ttl": 60,
  "columns": [
    "region",
    "revenue"
  ]
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "id": "72001",
    "code": "sales_by_region",
    "name": "区域销售额",
    "parent": "71001",
    "creator_id": "601",
    "version": 0
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。见[目录与查询摘要](#目录与查询摘要)，不含 draft。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 编码非法、语法错误或父目录不存在 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。新建需菜单，修改需 Edit，校验所有分支表 |
| 500 | "500" | 编码重复或存储失败 | 按 code 查询已有定义，避免重复创建 |

### I. 业务逻辑说明

创建时 code 在 APP 内唯一。更新按 id 全量覆盖草稿，必须保留原 code。省略 parent 会移回根目录。所有潜在表均需可读。已发布快照不受影响。

### J. 调用示例

保存 id，version 为 0 时尚未发布。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/save" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"code":"sales_by_region","name":"区域销售额","parent":"71001","sql":"SELECT region, sum(amount) AS revenue FROM d_sales WHERE true /* if region != null */ AND region = :region /* end */ GROUP BY region ORDER BY region","cache_ttl":60,"columns":["region","revenue"]}'
```

<a id="debug"></a>
## 调试已存草稿

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 调试已存草稿 |
| 接口描述 | 验证未发布的修改 |
| 请求路径 | /sql/debug |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需本操作菜单，Edit 和最终表权限 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 或 code 二选一，可带 params 和分页。调试前先保存。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 二选一 | 无 | 否 | 查询定义 ID，按字符串传递 |
| code | string | 二选一 | 无 | 否 | APP 内唯一，英文字母或下划线开头，后续允许数字，最多 63 字符 |
| params | object | 否 | {} | 否 | 键为参数名，值为标量或非空数组。可选条件值可为 null，禁止覆盖 ctx |
| page_num | integer | 否 | 1 | 否 | 从 1 开始，0 取默认，负数拒绝 |
| page_size | integer | 否 | 1000 | 否 | 0 取默认，负数拒绝，超过 10000 自动缩小 |
| count | boolean | 否 | false | 否 | 是否额外统计总行数 |

```json
{
  "id": "72001",
  "params": {
    "region": "华东"
  },
  "page_size": 20,
  "count": true
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "page_num": 1,
    "page_size": 20,
    "count": true,
    "columns": [
      "region",
      "revenue"
    ],
    "rows": [
      [
        "华东",
        12600
      ]
    ],
    "total": 1
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。见[分页结果](#分页结果)。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 草稿参数缺失或试图覆盖上下文 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。Edit 和最终表权限 |
| 429 | "429" | 并发或返回数据量超限 | 缩小范围或稍后重试 |
| 500 | "500" | 调试执行失败 | 检查草稿和实际字段 |

### I. 业务逻辑说明

始终加载已保存的草稿，不能额外传 SQL。运行只检查实际分支，调试不切换发布版本，也不写结果缓存。

### J. 调用示例

核对预览数据再发布。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/debug" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"72001","params":{"region":"华东"},"page_size":20,"count":true}'
```

<a id="publish"></a>
## 发布草稿

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 发布草稿 |
| 接口描述 | 让当前草稿正式生效 |
| 请求路径 | /sql/publish |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需独立发布菜单、Edit 和全部分支表权限 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 必填，note 可选。按服务器当前草稿生成快照。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 是 | 无 | 否 | 查询定义 ID，按字符串传递 |
| note | string | 否 | 空串 | 否 | 本次发布或回滚说明 |

```json
{
  "id": "72001",
  "note": "首版"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "id": "72001",
    "code": "sales_by_region",
    "name": "区域销售额",
    "parent": "71001",
    "creator_id": "601",
    "version": 1
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。见[目录与查询摘要](#目录与查询摘要)，version 为新版本。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 缺少 ID 或草稿校验失败 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。独立发布菜单、Edit 和全部分支表权限 |
| 500 | "500" | 发布事务失败 | 先查 history，确认版本再决定是否重试 |

### I. 业务逻辑说明

对草稿的所有候选表重新鉴权。在同一事务创建完整快照并更新版本号。重复发布会新增版本，失败保留原版本。

### J. 调用示例

记录新 version。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/publish" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"72001","note":"首版"}'
```

<a id="list"></a>
## 浏览目录和查询

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 浏览目录和查询 |
| 接口描述 | 为报表选择器加载目录和定义 |
| 请求路径 | /sql/list |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需本操作菜单，Read 或 Usage 可见查询摘要 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

发送空 JSON 对象，不要省略请求体。

```json
{}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "folders": [
      {
        "id": "71001",
        "name": "经营报表",
        "parent": "",
        "creator_id": "601"
      }
    ],
    "queries": [
      {
        "id": "72001",
        "code": "sales_by_region",
        "name": "区域销售额",
        "parent": "71001",
        "creator_id": "601",
        "version": 1
      }
    ]
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。folders 为目录数组，queries 为查询数组，元素见[目录与查询摘要](#目录与查询摘要)。均不返回草稿源码。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 请求格式错误 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。Read 或 Usage 可见查询摘要 |
| 500 | "500" | 读取目录或查询失败 | 检查 APP 迁移及数据库状态 |

### I. 业务逻辑说明

返回当前 APP 的目录和具备 Read 或 Usage 的定义摘要，按名称排序。不按目录继承授权，列表可见不保证能执行或编辑。

### J. 调用示例

用 parent 组树，保存查询 id 或 code。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/list" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{}'
```

<a id="detail"></a>
## 读取草稿

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 读取草稿 |
| 接口描述 | 打开草稿编辑器 |
| 请求路径 | /sql/detail |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需本操作菜单，Read |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 或 code 二选一。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 二选一 | 无 | 否 | 查询定义 ID，按字符串传递 |
| code | string | 二选一 | 无 | 否 | APP 内唯一，英文字母或下划线开头，后续允许数字，最多 63 字符 |

```json
{
  "id": "72001"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "id": "72001",
    "code": "sales_by_region",
    "name": "区域销售额",
    "parent": "71001",
    "creator_id": "601",
    "version": 1,
    "draft": {
      "sql": "SELECT region, sum(amount) AS revenue FROM d_sales WHERE true /* if region != null */ AND region = :region /* end */ GROUP BY region ORDER BY region",
      "cache_ttl": 60,
      "columns": [
        "region",
        "revenue"
      ]
    }
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。见[目录与查询摘要](#目录与查询摘要)，另含 draft 对象，见[定义内容](#定义内容)。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 未指定标识或同时指定两个 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。Read |
| 500 | "500" | 数据库连接异常 | 重新检查当前 APP |

### I. 业务逻辑说明

读取当前草稿，可能与执行版不同。仅有 Usage 的用户无法读取。更新时按 save 的要求提交完整内容。

### J. 调用示例

读取 draft，保留 code。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/detail" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"72001"}'
```

<a id="execute"></a>
## 执行发布版

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 执行发布版 |
| 接口描述 | 按编码或 ID 获取线上报表 |
| 请求路径 | /sql/execute |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需本操作菜单，Usage 和最终表权限 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 或 code 二选一，可带 params 和分页。禁止传入 SQL 正文。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 二选一 | 无 | 否 | 查询定义 ID，按字符串传递 |
| code | string | 二选一 | 无 | 否 | APP 内唯一，英文字母或下划线开头，后续允许数字，最多 63 字符 |
| params | object | 否 | {} | 否 | 键为参数名，值为标量或非空数组。可选条件值可为 null，禁止覆盖 ctx |
| page_num | integer | 否 | 1 | 否 | 从 1 开始，0 取默认，负数拒绝 |
| page_size | integer | 否 | 1000 | 否 | 0 取默认，负数拒绝，超过 10000 自动缩小 |
| count | boolean | 否 | false | 否 | 是否额外统计总行数 |

```json
{
  "code": "sales_by_region",
  "params": {
    "region": "华东"
  },
  "page_size": 20,
  "count": true
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "page_num": 1,
    "page_size": 20,
    "count": true,
    "columns": [
      "region",
      "revenue"
    ],
    "rows": [
      [
        "华东",
        12600
      ]
    ],
    "total": 1
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。见[分页结果](#分页结果)。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 尚未发布或缺参数 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。Usage 和最终表权限 |
| 429 | "429" | 并发或返回数据量超限 | 缩小范围或稍后重试 |
| 500 | "500" | 执行失败或超时 | 检查发布内容和查询范围 |

### I. 业务逻辑说明

只执行当前发布快照，不接受替换 SQL 或选择历史版本。即使命中缓存也重新校验授权。业务数据可能滞后，要求实时的报表应关闭缓存。

### J. 调用示例

核对分页值与 total。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/execute" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"code":"sales_by_region","params":{"region":"华东"},"page_size":20,"count":true}'
```

<a id="history"></a>
## 查看发布记录

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 查看发布记录 |
| 接口描述 | 核对发布内容和回滚来源 |
| 请求路径 | /sql/history |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需本操作菜单，Read |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 或 code 二选一。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 二选一 | 无 | 否 | 查询定义 ID，按字符串传递 |
| code | string | 二选一 | 无 | 否 | APP 内唯一，英文字母或下划线开头，后续允许数字，最多 63 字符 |

```json
{
  "id": "72001"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": [
    {
      "id": "73001",
      "query_id": "72001",
      "version": 1,
      "definition": {
        "sql": "SELECT region, sum(amount) AS revenue FROM d_sales WHERE true /* if region != null */ AND region = :region /* end */ GROUP BY region ORDER BY region",
        "cache_ttl": 60,
        "columns": [
          "region",
          "revenue"
        ]
      },
      "source": 0,
      "note": "首版",
      "creator_id": "601",
      "created_at": "2026-12-25T08:30:00+08:00"
    }
  ]
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。见[版本快照](#版本快照)，result 是数组。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 未按要求指定唯一查询标识 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。Read |
| 500 | "500" | 历史读取失败 | 核对 APP 和版本表状态 |

### I. 业务逻辑说明

按版本号倒序返回快照。未发布时数组为空。快照 id 不能用作回滚请求的查询 id。

### J. 调用示例

选择 version，保留 query_id。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/history" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"72001"}'
```

<a id="rollback"></a>
## 从历史版本发布

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 从历史版本发布 |
| 接口描述 | 恢复历史执行内容 |
| 请求路径 | /sql/rollback |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需独立回滚菜单、Edit 和全部分支表权限 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 是查询定义 ID，version 是来源版本号，两者必填。note 可选。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 是 | 无 | 否 | 查询定义 ID，按字符串传递 |
| note | string | 否 | 空串 | 否 | 本次发布或回滚说明 |
| version | integer | 是 | 无 | 否 | 正整数，所选历史版本号 |

```json
{
  "id": "72001",
  "version": 1,
  "note": "恢复首版"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "id": "72001",
    "code": "sales_by_region",
    "name": "区域销售额",
    "parent": "71001",
    "creator_id": "601",
    "version": 2
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。见[目录与查询摘要](#目录与查询摘要)。通过 history 核对 source。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 版本不存在或小于 1 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。独立回滚菜单、Edit 和全部分支表权限 |
| 500 | "500" | 快照或指针写入失败 | 回查 history 和当前 version |

### I. 业务逻辑说明

复制指定历史快照并重新检查所有表，生成新版本并记录 source。草稿不变。重复操作会继续产生新版本。

### J. 调用示例

确认产生了更大的 version。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/rollback" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"72001","version":1,"note":"恢复首版"}'
```

<a id="export"></a>
## 提交报表导出

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 提交报表导出 |
| 接口描述 | 导出即时查询或已发布报表 |
| 请求路径 | /sql/export |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需导出菜单及对应 query 或 execute 权限 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

sql、id、code 三选一，可带 params。导出原查询范围，预览页码不影响导出。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 三选一 | 无 | 否 | 查询定义 ID，按字符串传递 |
| code | string | 三选一 | 无 | 否 | APP 内唯一，英文字母或下划线开头，后续允许数字，最多 63 字符 |
| sql | string | 三选一 | 无 | 否 | 单条受限 SELECT，使用物理表名和命名参数 |
| params | object | 否 | {} | 否 | 键为参数名，值为标量或非空数组。可选条件值可为 null，禁止覆盖 ctx |

```json
{
  "code": "sales_by_region",
  "params": {
    "region": "华东"
  }
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "id": "670d2aed-7d1c-4860-9b14-c9158b271403"
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。id 为新任务的非空字符串，仅代表受理成功。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 未选来源、混用来源或未发布 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。导出菜单及对应 query 或 execute 权限 |
| 429 | "429" | 进程内任务已达 32 个 | 缩小范围或稍后重试 |
| 500 | "500" | 准备查询失败 | 检查查询定义，后台异常另查 progress |

### I. 业务逻辑说明

提交时固定语句、版本和参数。后台重新鉴权，读取完整结果，保留 SQL 内部 LIMIT，不使用预览分页。重复提交产生独立任务，任务满额时稍后重试。

### J. 调用示例

用任务 id 查询进度。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/export" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"code":"sales_by_region","params":{"region":"华东"}}'
```

<a id="progress"></a>
## 查看本人任务

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 查看本人任务 |
| 接口描述 | 等待导出任务完成 |
| 请求路径 | /sql/progress |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需本操作菜单，当前 APP、部门、提交人一致，仍具备导出及来源权限 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 必填，使用 export 返回的任务 ID。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 是 | 无 | 否 | export 返回的任务 ID |

```json
{
  "id": "670d2aed-7d1c-4860-9b14-c9158b271403"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": {
    "id": "670d2aed-7d1c-4860-9b14-c9158b271403",
    "status": "已完成",
    "total": 1
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。id 为任务字符串。status 为处理中、已完成或失败。total 为整数，仅完成时代表实际数据行数，不含表头。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 任务请求体格式错误 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝，也可能任务不存在或已过期 | 核对身份和授权。当前 APP、部门、提交人一致，仍具备导出及来源权限 |
| 500 | "500" | 服务异常 | 核对原实例和任务状态 |

### I. 业务逻辑说明

每次轮询重新校验身份及权限。处理结束后保留一小时，需访问原实例。重启后任务无法恢复。失败时先核对权限、行数和体积。

### J. 调用示例

仅已完成时下载。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/progress" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"670d2aed-7d1c-4860-9b14-c9158b271403"}'
```

<a id="download"></a>
## 下载最终文件

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 下载最终文件 |
| 接口描述 | 保存生成的工作簿 |
| 请求路径 | /sql/download |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需下载菜单、任务归属及与进度查询相同的来源权限 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 必填。完成后在原实例请求，文件名 report.xlsx。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 是 | 无 | 否 | export 返回的任务 ID |

```json
{
  "id": "670d2aed-7d1c-4860-9b14-c9158b271403"
}
```

### F. Response

HTTP 200，正文为 XLSX 文件流，示例首行为 region 和 revenue，数据行为华东和 12600。

```http
Content-Disposition: attachment; filename="report.xlsx"
Content-Type: application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
```

### G. 响应字段说明

成功时没有 JSON 外层。Content-Disposition 指示附件文件名，正文为 XLSX 字节，错误见[公共响应](#公共响应)。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 文件未就绪或任务失败 | 对照 E 节修正请求，仅在任务完成后下载 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝，也可能任务不存在或已过期 | 核对身份和授权。与 progress 相同，另需下载菜单 |
| 500 | "500" | 服务异常 | 检查进度和临时文件存储 |

### I. 业务逻辑说明

仅任务所有者可在有效期内重复下载。撤权后拒绝。先看 HTTP 状态，错误响应不能当成工作簿保存。

### J. 调用示例

检查附件与首行列名。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/download" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"670d2aed-7d1c-4860-9b14-c9158b271403"}' --output report.xlsx
```

<a id="logs"></a>
## 检索执行日志

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 检索执行日志 |
| 接口描述 | 排查报表执行和缓存命中 |
| 请求路径 | /sql/logs |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需日志菜单，可读当前 APP 日志 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 为查询定义 ID，actor 为操作者 ID，since 为 RFC3339 起始时间，status 为结果状态，均可选。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 否 | 无 | 否 | 按 query_id 筛选，非日志 ID |
| actor | string | 否 | 空串 | 否 | 按执行人 creator_id 匹配 |
| since | string | 否 | 无 | 否 | RFC3339 时间，包含该时刻 |
| status | string | 否 | 空串 | 否 | 精确匹配日志状态，例如 ok |

```json
{
  "id": "72001",
  "actor": "601",
  "since": "2026-12-25T08:30:00+08:00",
  "status": "ok"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true,
  "result": [
    {
      "id": "74001",
      "creator_id": "601",
      "action": "execute",
      "query_id": "72001",
      "code": "sales_by_region",
      "version": 1,
      "ms": 6,
      "rows": 1,
      "hit": false,
      "status": "ok",
      "created_at": "2026-12-25T08:30:00+08:00"
    }
  ]
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。见[执行记录](#执行记录)，result 是数组。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | since 格式错误 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。日志菜单可读当前 APP 日志 |
| 500 | "500" | 日志检索失败 | 核对迁移和日志表 |

### I. 业务逻辑说明

按创建时间倒序最多返回 200 条。筛选条件同时生效。仅保存执行元数据，提交导出与后台执行分别记录。写入新日志时清理超过 30 天的记录。

### J. 调用示例

核对 action、status、ms 和 hit。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/logs" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"72001","actor":"601","since":"2026-12-25T08:30:00+08:00","status":"ok"}'
```

<a id="delete"></a>
## 删除查询

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 删除查询 |
| 接口描述 | 移除不再使用的查询定义 |
| 请求路径 | /sql/delete |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需本操作菜单，Delete |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 必填，指向定义。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 是 | 无 | 否 | 查询定义 ID，按字符串传递 |

```json
{
  "id": "72001"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。仅检查[公共响应](#公共响应)的 success，不返回 result。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 缺少查询 ID | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。Delete |
| 500 | "500" | 删除事务失败 | 回查 list 后再决定是否重试 |

### I. 业务逻辑说明

同一事务删除定义和全部快照。执行日志按保留策略清理。再次删除可能返回 403。操作无法通过 rollback 恢复。

### J. 调用示例

在 list 中确认消失。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/delete" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"72001"}'
```

<a id="remove_folder"></a>
## 删除空目录

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 删除空目录 |
| 接口描述 | 清理当前用户的空目录 |
| 请求路径 | /sql/remove_folder |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 需本操作菜单，仅创建人 |
| 接口状态 | 核心流程已验证，正式模板授权待联调 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传入登录凭据，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

id 必填，指向目录。

| 字段 | 类型 | 必填 | 默认值 | 允许 null | 约束 |
| --- | --- | --- | --- | --- | --- |
| id | string | 是 | 无 | 否 | 目录 ID |

```json
{
  "id": "71001"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "message": "ok",
  "success": true
}
```

### G. 响应字段说明

顶层见[公共响应](#公共响应)。仅检查[公共响应](#公共响应)的 success，不返回 result。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 缺少 ID 或目录不为空 | 对照 E 节修正请求 |
| 401 | "401" | 登录缺失或失效 | 重新登录原 APP |
| 403 | "403" | 操作或资源访问被拒绝 | 核对身份和授权。仅创建人 |
| 500 | "500" | 删除事务失败 | 回查目录树确认状态 |

### I. 业务逻辑说明

先移动或删除子目录和查询。服务在事务中检查引用，不递归删除。成功后用 list 核对，重复删除可能返回 403。

### J. 调用示例

在 list 中确认目录消失。

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/sql/remove_folder" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"71001"}'
```

## 实现与验证依据

本地测试经 Eta 正常启动和 APP 迁移，覆盖 17 个接口的核心流程、未登录拒绝、非模板表拒绝、发布回滚和下载后读取 XLSX 单元格。示例数据已替换。故障和限额按代码列出，未逐个注入故障。Template 公共函数仍为占位，当前另查模板归属和 Read 授权，正式撤权场景待联调。

[路由](../../../pkg/module/customsql/init.go) · [请求与错误处理](../../../pkg/module/customsql/controller.go) · [查询执行](../../../pkg/module/customsql/service.go) · [版本事务](../../../pkg/module/customsql/store.go) · [导出](../../../pkg/module/customsql/export.go) · [HTTP 测试](../../../pkg/module/customsql/http_test.go)
