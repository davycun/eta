# Template 与动态业务表 API

[分步建表](readme.md) · [浏览器调用](examples.md) · [Go 接入](development.md) · [OpenAPI 3.0.3](../../../openapi/openapi.json)

| 目标 | 定义接口 | 业务数据接口 | 成功判据 |
| --- | --- | --- | --- |
| [查询](../../api/query.md) | POST /template/query | POST /data/{code}/query | result.data 数组，按需取 total |
| [详情](../../api/detail.md) | POST /template/detail/{id} | POST /data/{code}/detail/{id} | data[0] 的 id 与请求一致 |
| [创建](../../api/create.md) | POST /template/create | POST /data/{code}/create | rows_affected 符合预期，回查成功 |
| [按版本修改](../../api/update.md) | POST /template/update | POST /data/{code}/update | data.success_data 含目标，检查 err_data |
| [按条件修改](../../api/update-by-filters.md) | POST /template/update_by_filters | POST /data/{code}/update_by_filters | 核对 rows_affected 和修改后的记录 |
| [按版本删除](../../api/delete.md) | POST /template/delete | POST /data/{code}/delete | 核对 rows_affected 和原 ID |
| [按条件删除](../../api/delete-by-filters.md) | POST /template/delete_by_filters | POST /data/{code}/delete_by_filters | 核对实际影响范围 |
| [计数](../../api/count.md) | POST /template/count | POST /data/{code}/count | result.total，零值可能省略 |
| [分组](../../api/aggregate.md) | POST /template/aggregate | POST /data/{code}/aggregate | 每组一行，读取指定别名 |
| [窗口](../../api/partition.md) | POST /template/partition | POST /data/{code}/partition | 保留明细，附加统计列 |

两组均由 [EntityConfig](../../../pkg/eta/datin/entity_config.go) 和[通用注册器](../../../pkg/core/controller/registry.go)发布，使用通用处理器。表格第一列链接请求体、参数类型和响应。替换文档中的字典字段后再调用。两组支持[导入](../../api/import.md)和[导出](../../api/export.md)。没有额外的建表或发布接口。

## 调用约定

- BaseUrl 是 `/template` 或 `/data/{code}`，前接部署的 API 基址。路径占位符替换成 URL 编码后的值。没有必需查询参数。使用 POST 和 JSON。除[公开提交](#访问范围)外须提供[登录](../../api/authentication.md)返回的原始 Authorization。APP 成员能创建模板，查询仅返回有 Read 权限的模板。参见[权限与数据归属](development.md#权限与数据归属)。
- **模板 id** 指向 t_template 的定义，**code** 选择动态表，**记录 id** 定位某次巡检。三者都是字符串。updated_at 是该行最新的毫秒版本号。模板与业务行各有自己的版本。
- 同时检查 HTTP、[响应](../../api/response.md)的 success 和 result。以下响应只保留相关字段，用示意 ID 和时间。curl 使用不带尾斜杠的 ETA_BASE_URL、当前登录的 ETA_AUTHORIZATION。

## 定义字段

| 字段 | JSON 类型 | 创建要求及限制 |
| --- | --- | --- |
| namespace | string | 可选，建议填业务命名空间。不能隔离同一 APP 下的重名 code |
| code | string | 可选，缺省由服务生成。模板表内唯一，创建后不能修改 |
| title / alias | string | 可选，展示名称和别名，不参与数据路由 |
| status | string | 必填，ready 或 disable。动态读取要求 ready |
| table | object | 必填。修改前读取完整对象并保留已有配置 |
| table.table_name | string | 可选，默认 d_ 加 code，创建后不能修改 |
| table.fields | object[] | 必填，按业务列定义。提供至少一列，避免与公共列重名 |
| table.fields[].name | string | 必填，业务列名。创建回调接受英文字母、数字、下划线和汉字 |
| table.fields[].title / comment | string | 各自必填，展示标题和列说明 |
| table.fields[].type | string | 必填，使用[字段类型](entity.md)中的注册名 |
| table.fields[].binding_tag | string | 可选，如 required。编辑和条件更新的校验范围不同，前端也要校验 |
| table.fields[].default / gorm_tag / es_tag | string | 可选，高级元数据。各驱动支持情况需验证 |
| table.indexes | object[] | 可选。每项 fields 为业务列名数组，class 可用 UNIQUE，type、option 依数据库而定 |
| table.history / field_updater | boolean | 可选，分别启用数据历史、字段更新人相关处理 |
| table.ra_db_fields | string[] | 可选，列名来自已声明业务列 |

两类实体均参考[公共字段](../../api/base-entity.md)。业务数据可写列由实际 table.fields 和服务端约束决定。示例只有 device_name、outcome 两个 string。禁止将 table、模板 ID、组件状态或整个查询响应当作业务数据提交。高级配置见[实体专题](entity.md)。

## 编码解析规则

[LoadByCode](../../../pkg/module/template/cache.go) 在当前 APP 内先精确比较 code。只有没有同名编码时，才按实际物理表名查找，包括自定义 table.table_name。以下示例假定两个模板均为 ready。

| 请求 | 命中的 code | 物理表 | 原因 |
| --- | --- | --- | --- |
| POST /data/device/query | device | d_device | 编码一致 |
| POST /data/d_device/query | d_device | d_d_device | 精确编码优先，即使另一个模板的物理表叫 d_device |
| POST /data/d_d_device/query | d_device | d_d_device | 没有名为 d_d_device 的编码，回退到表名 |

如果 APP 里只有 device，/data/d_device/query 才会通过表名命中 device。若编码 d_device 存在但已禁用，则直接报错。同一表名对应多份定义且无匹配编码时拒绝选择。device、evice、_device 和 ddevice 均是独立编码。自定义表名为 inventory 时使用该真实名称回退，不会自动补出一个 d_ 别名。

**客户端始终保存并发送精确 code。** 物理表名用于兼容已有调用，新增同名编码会改变旧路径的目标。升级前核对旧调用、授权配置和数据归属。未包含此修复的旧服务可能裁掉编码开头的 d 和下划线，连接旧版本时先核实部署。

## 查询与创建定义

以下函数可在同一 Bash 会话中复用。调用前从安全的会话环境提供两个变量。返回原始 JSON，HTTP 成功仍须检查业务结果。

```sh
eta_post() {
  curl --silent --show-error --fail-with-body \
    -H "Authorization: ${ETA_AUTHORIZATION:?}" -H 'Content-Type: application/json' \
    --data-binary "$2" "${ETA_BASE_URL:?}$1"
}
eta_post /template/query '{"filters":[{"column":"code","operator":"=","value":"inspection"}],"columns":["id","code","namespace","status","table"],"page_size":2,"auto_count":true}'
```

调用者确认缺表且获准建表后执行一次。已有表则跳过。每次创建一个定义方便失败时核对。

```sh
eta_post /template/create '{"data":[{"namespace":"demo","code":"inspection","title":"设备巡检","status":"ready","table":{"fields":[{"name":"device_name","title":"设备名称","type":"string","comment":"设备显示名称","binding_tag":"required"},{"name":"outcome","title":"巡检结果","type":"string","comment":"巡检结果编码"}]}}]}'
```

创建成功可见 `result.rows_affected = 1`。重新执行查询，期望得到以下结构。

```json
{
  "code":"200","success":true,
  "result":{"total":1,"data":[{
    "id":"1001","namespace":"demo","code":"inspection","status":"ready",
    "table":{"table_name":"d_inspection","fields":[
      {"name":"device_name","title":"设备名称","type":"string","comment":"设备显示名称","binding_tag":"required"},
      {"name":"outcome","title":"巡检结果","type":"string","comment":"巡检结果编码"}
    ]}
  }]}
}
```

## 写入并筛选巡检记录

切换为业务用户的登录凭据。在空测试表中写入两条，再按[过滤条件](../../api/filters/readme.md)查询异常。

```sh
eta_post /data/inspection/create '{"data":[{"device_name":"一号泵","outcome":"ok"},{"device_name":"二号泵","outcome":"issue"}]}'
eta_post /data/inspection/query '{"filters":[{"column":"outcome","operator":"=","value":"issue"}],"columns":["id","updated_at","device_name","outcome"],"page_num":1,"page_size":20,"auto_count":true}'
```

```json
{"code":"200","success":true,"result":{"total":1,"data":[{"id":"2001","updated_at":1700000000000,"device_name":"二号泵","outcome":"issue"}]}}
```

将本次返回的 id、updated_at 填入 update 的 data 数组。以下仅展示请求体。

```json
{"data":[{"id":"2001","updated_at":1700000000000,"outcome":"ok"}]}
```

检查成功项后 POST /data/inspection/detail/2001，body 为 `{}`，从 result.data[0] 读取新版本。按条件修改使用单个 data 对象，条件删除只传 filters。两者均须先查询和计数，不受当前页限制，不能提供逐行版本保护。详见[条件写入与统计](dynamic-api.md)。

## 异常与边界

| 现象 | 处理 |
| --- | --- |
| 401 或 403 | 重新登录或核实目标 APP、接口授权及数据范围。不要因此建表 |
| 查询为空、模板不存在或未 ready | 核对 code、APP、状态和可见范围。旧登记仍需人工核对 |
| 创建失败、重名或超时 | 精确回查并比对字段和索引。检查物理表是否存在，避免盲目重试 |
| HTTP 200 但业务 code 为 "404"、有失败项或影响行数不符 | 保留草稿，刷新版本和权限后再决定是否提交 |
| 定义更新或删除 | 可能改变列、索引、触发器或重命名整表。普通页面只能使用 /data 下的接口 |

[通用错误](../../api/error.md) · [结构变更](development.md#变更已有表)。/template_history 使用受限方法注册分支，目前不作为可用的历史查询契约，原因见[注册限制](../../api/readme.md)。

[本地 HTTP 验证](../../../pkg/module/template/data/documented_test.go)覆盖模板创建、精确查询、动态表十项操作和无登录请求。其中 TestTemplateMemberAccess 使用非管理员成员创建模板、读取字段、批量写入并查回两条记录，另验证未登录创建返回 401 且未建表。模板结构更新、禁用、删除及高级数据库特性按源码说明，需在目标环境单独验收。

## 访问范围

参见[模板权限设计](design.md)和[升级要求](database.md)。公开提交只开放 POST /data/{code}/create，无令牌时必须提供 X-App-Id。

创建问卷时在模板定义顶层设置 `"type":"public"`。页面应预先知道题目字段。下面假设 survey 的 answer 为文本字段。

```sh
curl -X POST "$ETA_BASE_URL/data/survey/create" \
  -H "X-App-Id: $ETA_APP_ID" -H 'Content-Type: application/json' \
  -d '{"data":[{"answer":"满意"}]}'
```

成功时检查 success 和 result.rows_affected 为 1。公开提交不返回记录 ID。无登录或授权的受访者只能填写，不能读定义、答案、统计或批量导入。有效登录的非创建者普通成员也走直接公开填写限制。公开填写不套用内部 Create 规则。失效令牌返回 401，超量和伪造身份返回 403。详见[权限与数据归属](development.md#权限与数据归属)。
