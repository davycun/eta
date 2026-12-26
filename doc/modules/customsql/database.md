# 自定义 SQL 数据库设计

[设计](design.md) · [接口](api.md) · [实体定义](../../../pkg/module/customsql/entity.go) · [表名常量](../../../pkg/eta/constants/tablename.go) · [注册清单](../../../pkg/eta/datin/entity_config.go) · [迁移验收](../../../pkg/module/customsql/http_test.go)

## 1. 模型和数据归属

| Go 实体 | EntityConfig.Name | 表名常量 | 物理表 | Order |
| --- | --- | --- | --- | ---: |
| Query | eta_sql_query | TableSQLQuery | t_sql_query | 800 |
| Version | eta_sql_version | TableSQLVersion | t_sql_version | 799 |
| Folder | eta_sql_folder | TableSQLFolder | t_sql_folder | 798 |
| ExecutionLog | eta_sql_log | TableSQLLog | t_sql_log | 797 |

四个实体均嵌入 [entity.BaseEntity](../../../pkg/core/entity/entity.go)，使用 NamespaceEta、LocatedApp、Migrate=true、DisableApi=true。Query 的 BaseUrl 为 /sql。专用控制器负责区分源码读权、执行权和发布权。自动 CRUD 和按实体编码的组合写入均不得直接修改快照。

连接取当前登录上下文的 GetAppGorm()。TableName(nil) 返回表名常量，有 Namer 时委托其添加 schema。服务端以当前 APP ID 写入 app 并按 app 限定查询。元数据、业务表、角色关联均限定在同一 APP。即时查询不保存查询定义。分页和执行限制不产生持久记录。

```mermaid
erDiagram
    T_SQL_FOLDER o|--o{ T_SQL_FOLDER : "parent"
    T_SQL_FOLDER o|--o{ T_SQL_QUERY : "parent"
    T_SQL_QUERY ||--o{ T_SQL_VERSION : "query_id"
    T_SQL_QUERY o|--o{ T_SQL_LOG : "query_id"
    T_SQL_QUERY ||--o{ R_AUTH2ROLE : "from_id"
    T_TEMPLATE ||--o{ R_AUTH2ROLE : "from_id"
    T_SQL_FOLDER {
        varchar id PK
        text app
        text name
        text parent
    }
    T_SQL_QUERY {
        varchar id PK
        text app
        text code
        text parent
        text draft
        bigint version
    }
    T_SQL_VERSION {
        varchar id PK
        text query_id
        bigint version
        text snapshot
        bigint source
    }
    T_SQL_LOG {
        varchar id PK
        text query_id
        bigint version
        text action
        text status
    }
    T_TEMPLATE {
        varchar id PK
        text code
    }
    R_AUTH2ROLE {
        varchar from_id
        varchar to_id
        text from_table
        text auth_table
        bigint auth_type
    }
```

图中关系均为逻辑引用，不创建跨表外键。根目录用空字符串表示。日志允许没有定义 ID，也允许引用已删除的定义。权限关联须同时限定 from_table、auth_table 和角色，不能只按 from_id 查找。

## 2. 字段字典

以下按 PostgreSQL 实际迁移结果和 GORM 标签整理。表中“服务写入”指 Go 层赋值，不表示数据库设有 DEFAULT。除标明者外，业务列没有独立数据库默认值。

### 2.1 四表公共字段

继承 [BaseEntity 公共字段](../../api/base-entity.md)，实际标签见 [Go 定义](../../../pkg/core/entity/entity.go)。id 是 varchar(255) 主键，服务生成。eid 自增，updated_at 按毫秒更新，两者有普通索引。creator_id 是归属和授权依据。更新及发布在服务端加锁，专用请求不要求调用者传 updated_at。

四表各自声明 App 字段，对应非空 text 列 app，无数据库默认值，取当前登录 APP，响应隐藏。

### 2.2 t_sql_folder · 目录

| 列 | Go 字段 | Go 类型 | PostgreSQL | 可空 | 约束与用途 |
| --- | --- | --- | --- | --- | --- |
| name | Name | string | text | 否 | 非空显示名称，同级重名没有数据库唯一约束 |
| parent | Parent | string | text | 否 | 上级目录 ID 或根目录空字符串，普通索引 |

父目录必须存在于当前 APP。移动前沿 parent 回查祖先，拒绝自身及循环。只允许创建者更新、删除。存在直接子目录或查询时禁止删除。目录用于归类，权限不沿目录继承。

### 2.3 t_sql_query · 预定义查询

| 列 | Go 字段 | Go 类型 | PostgreSQL | 可空 | 约束与用途 |
| --- | --- | --- | --- | --- | --- |
| code | Code | string | text | 否 | APP 内唯一，创建后不可更名，规则为 `^[A-Za-z_][A-Za-z_0-9]{0,62}$` |
| name | Name | string | text | 否 | 必填显示名 |
| parent | Parent | string | text | 否 | t_sql_folder.id 或空字符串，有索引 |
| draft | Draft | Definition | text | 否 | GORM serializer:json，完整覆盖，普通列表隐藏 |
| version | Version | int | bigint | 否 | 数据库默认 0，正数指向当前已发布版本号 |

### 2.4 t_sql_version · 不可变发布快照

| 列 | Go 字段 | Go 类型 | PostgreSQL | 可空 | 约束与用途 |
| --- | --- | --- | --- | --- | --- |
| query_id | QueryID | string | text | 否 | 逻辑引用 t_sql_query.id |
| version | Version | int | bigint | 否 | 在同一查询内递增，从 1 开始 |
| snapshot | Snapshot | Definition | text | 否 | GORM serializer:json，HTTP 输出字段为 definition |
| note | Note | string | text | 否 | 发布说明，未传写空字符串 |
| source | Source | int | bigint | 否 | 默认 0 表示普通发布，回滚时记录来源版本号 |

draft 和 snapshot 的 JSON 结构相同。sql 为带条件的源文本，required 为必填参数名，columns 为返回列说明，cache_ttl 为秒数。名称、目录和权限属于资源本身，不随执行快照回滚。用户、角色、时间和实际绑定值只在请求内解析。

```json
{
  "sql": "SELECT region, sum(amount) AS revenue FROM d_sales WHERE true /* if region != null */ AND region = :region /* end */ GROUP BY region ORDER BY region",
  "columns": ["region", "revenue"],
  "cache_ttl": 60
}
```

### 2.5 t_sql_log · 执行日志

| 列 | Go 字段 | Go 类型 | PostgreSQL | 可空 | 约束与用途 |
| --- | --- | --- | --- | --- | --- |
| action | Action | string | text | 否 | query、debug、execute、export、export_result、download |
| query_id | QueryID | string | text | 是 | 查询 ID，即时查询可为空，普通索引 |
| code | Code | string | text | 是 | 执行时的查询编码 |
| version | Version | int | bigint | 是 | 实际执行的发布版，非正式执行为 0 |
| millis | Millis | int64 | bigint | 是 | 耗时毫秒，HTTP 字段 ms |
| rows | Rows | int | bigint | 是 | 返回或导出的行数 |
| hit | Hit | bool | boolean | 是 | 是否命中发布版结果缓存 |
| status | Status | string | text | 否 | ok 或脱敏的失败原因 |

执行人、执行时间分别使用 creator_id 和 created_at。模块不将 SQL 文本、绑定参数、令牌和结果行写入日志。写入日志时按当前 APP 清理早于 30 天的记录。进入模块前已被登录或菜单中间件拦截的请求不产生本表记录。

## 3. 索引与事务

| 表 | 索引列 | 类型 | 建立方式与验证 |
| --- | --- | --- | --- |
| 四表 | id | 主键 | BaseEntity，四个主键均由 pg_indexes 核对 |
| t_sql_query | app, code | 唯一 | Query.AfterMigrator 创建 idx_t_sql_query_app_code，拒绝同一 APP 重复编码 |
| t_sql_version | query_id, version | 唯一 | Version.AfterMigrator 创建 idx_t_sql_version_query_id_version，防止相同版本重复插入 |
| t_sql_query、t_sql_folder | parent | 普通 | GORM index，用于目录引用检查 |
| t_sql_log | app、query_id | 两个独立普通索引 | GORM index，限制 APP 并检索单个查询 |

1. 目录与查询写入使用同一 APP 的事务级 advisory lock。更新已有定义时使用行锁。目录删除先检查子目录和引用，检查与删除共用事务。
2. 发布读取草稿，检查全部分支表权限，生成版本号并插入快照，再更新定义指针。任一步失败回滚。执行者按指针读取快照，无权用参数选择历史版本。
3. 回滚 V1 时若当前为 V2，则写入 V3 并置 source=1。历史 V1、V2 与未发布草稿均保留。删除定义时同事务删除所属快照，保留执行日志。角色关系的生命周期由授权模块管理。
4. 按本次条件展开后的真实表名核验 t_template。复用 r_auth2role，查询授权的 from_table 和 auth_table 为 t_sql_query。Usage 不含源码读取权。
5. 导出任务使用进程内 DataTask 状态和临时 XLSX 文件，不在这四张表内保存文件。缓存也位于进程内，不跨实例共享。重启后无法恢复已有任务。

## 4. 迁移、兼容与恢复

1. [注册入口](../../../pkg/eta/datin/entity_config.go) 将四表加入 APP 迁移清单。[服务启动](../../../cmd/server/lifecycle_init.go) 迁移平台库，创建 APP 时触发 APP 迁移。已有 APP 按 [迁移指南](../../../doc/modules/migration/readme.md) 限定具体 APP 和 db。不得省略 app_ids 触发所有应用迁移。
2. [统一迁移器](../../../pkg/core/migrate/migrate.go) 先按顺序处理表结构，再调用 AfterMigrator 创建业务索引。SQL 模块不另设 AutoMigrate 入口。迁移失败先核对目标 schema、已有表、空值和重复键，不假设此前 DDL 全部撤销。
3. 若某部署手工运行过旧联调版迁移，先备份并停止写入。旧版 owner、author、actor 需核对 creator_id，旧快照的 id 曾表示定义 ID，需保留为 query_id 并为每行生成独立 id。先在副本验证版本关系和基础审计字段，再决定转换。当前不提供自动破坏性转换，不能在有旧数据时直接覆盖。
4. 停用先撤销菜单授权、停止新任务，保留定义和历史。恢复应用版本前核对数据兼容，禁止直接删表。已有 APP 两次迁移与随机测试数据清理由 [TestSQLHTTP](../../../pkg/module/customsql/http_test.go) 验证，实际旧版数据转换未验证。
