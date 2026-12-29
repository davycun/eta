# Eta

[完整开发指南](doc/readme.md) · [AI 技能安装指南](skills/readme.md) · [会议室预约示例](demo/room-booking/README.md) · [前端接入](doc/client.md) · [通用接口](doc/api.md) · [巡检表单实战](doc/modules/template/examples.md)

Eta 是一个用 Go 编写、基于 Gin 和 GORM 的 Web 应用框架。仓库提供了可直接启动的后台服务，内置应用管理、组织与权限、动态表单、数据查询、文件存储和变更订阅等模块。

[快速开始](#快速开始) · [推荐构建方式](#推荐构建方式) · [架构与目录](#架构与目录) · [实体与数据库](#实体与数据库) · [接口实战](#接口实战) · [功能模块](#功能模块) · [扩展开发](#扩展开发) · [测试与诊断](#测试与诊断)

## 快速开始

### 本地启动与调试

使用 [go.mod](go.mod) 指定的 Go 版本（当前为 1.27.4）和带 Compose v2 或更高版本的 Docker。本例在宿主机运行 Eta，只用容器启动 PostgreSQL 和 Redis。已有独立开发实例时，可跳过 Compose，直接填写连接参数。

**首次启动和集成测试都会执行迁移。** 请使用允许写入的独立数据库和 Redis。检查终端或 IDE 中的 `MDT_CONFIG_SERVER`、`MDT_CONFIG_SERVER_FORCE`，避免配置中心覆盖本地连接。

#### 1. 准备本地文件

```sh
git clone https://github.com/davycun/eta.git
cd eta
go mod download
mkdir -p .local
cp -n examples/local/docker-compose.yml .local/docker-compose.yml
cp -n examples/local/config.example.yml .local/config_local.yml
```

已克隆仓库时从项目根目录执行后四条命令即可。`cp -n` 保留已有文件。Git 忽略整个 `.local/`，克隆后需要自行创建。可提交的脱敏模板在 [examples/local](examples/local)。

```text
.local/
├── docker-compose.yml   # PostgreSQL 和 Redis
├── config_local.yml     # Eta 启动和 http_tes 共用
└── data/                # 容器启动后生成
    ├── postgres/
    └── redis/
```

在两个 YAML 文件中分别替换 `CHANGE_ME_POSTGRES` 和 `CHANGE_ME_REDIS`。同一服务在两份文件中的密码必须一致。可以运行两次 `openssl rand -hex 24` 生成本机专用值。模板通过 Redis 启动参数设置密码，无需额外创建 redis.conf 或 users.acl。已有 ACL 配置时，按实际用户填写 `redis.username` 和 `redis.password`。

| 依赖 | 宿主机地址 | [Eta 配置](examples/local/config.example.yml) |
| --- | --- | --- |
| PostgreSQL 18 | 127.0.0.1:15432 | 用户 postgres，dbname 为 postgres，schema 为 eta_dev |
| Redis 8 | 127.0.0.1:16379 | db 为 2 |
| Eta HTTP | 127.0.0.1:8080 | server.port |
| 监控 | 127.0.0.1:6060 | monitor.port |

#### 2. 启动依赖和服务

在仓库根目录执行。先确认两个依赖均为 healthy。

```sh
docker compose -p eta-local -f .local/docker-compose.yml up -d --wait
docker compose -p eta-local -f .local/docker-compose.yml ps
go run . server -c .local/config_local.yml
```

在另一个终端验证 HTTP、数据库和缓存连接。

```sh
curl -fsS http://127.0.0.1:8080/health
curl -fsS 'http://127.0.0.1:8080/health?middleware=database,redis'
```

第一条应返回 `"message":"ok"`。第二条还应返回 HTTP 200，且 `database.health` 和 `redis.health` 均为 true。确认目标应用的[迁移范围](doc/modules/migration/readme.md)后再调试业务接口。

#### 3. 断点调试

**GoLand** 中新建 Go Build 配置，Run kind 选 Package，Package 填 `github.com/davycun/eta`，Working directory 选仓库根目录，Program arguments 填 `server -c .local/config_local.yml`。停止已占用相同端口的命令行服务后点击 Debug。

**VS Code** 安装 Go 扩展与 Delve 后，可将以下配置加入 `.vscode/launch.json`。已有配置时只追加 configurations 中的条目。

```json
{
  "version": "0.2.0",
  "configurations": [
    {
      "name": "Eta 本地调试",
      "type": "go",
      "request": "launch",
      "mode": "debug",
      "program": "${workspaceFolder}",
      "cwd": "${workspaceFolder}",
      "args": ["server", "-c", ".local/config_local.yml"]
    }
  ]
}
```

在 [Health](pkg/core/middleware/health.go) 设置断点，再请求 `/health`。也可以直接调试[集成测试](#测试与诊断)，无需另起 Eta 服务。HTTP 与监控端口监听所有网络接口，请勿将调试环境暴露到公网。

#### 4. 停止与排查

按 Ctrl+C 停止 Eta，或在 IDE 中停止调试。以下命令只停止并移除本示例的 Compose 容器和网络，保留 `.local/data/`。

```sh
docker compose -p eta-local -f .local/docker-compose.yml down
```

- 端口冲突时同步修改 [Compose](examples/local/docker-compose.yml) 的宿主机端口和 Eta 连接端口。已有本地 Compose 项目时，沿用其项目名和启动方式，避免对同一数据目录启动两套容器。
- 排查依赖启动失败可运行 `docker compose -p eta-local -f .local/docker-compose.yml logs --tail=60 postgres redis`。PostgreSQL 初始化变量只在空数据目录生效，已初始化的数据库需要按原凭据连接或在库内修改密码。
- 使用达梦数据库可参考 [Dev Container 配置](.devcontainer/config.yml) 和 [Compose 文件](.devcontainer/docker-compose.yml)。

### 推荐构建方式

**生产环境推荐启用 CGO**，尤其适合对冷启动、内存占用敏感或频繁执行即时 SQL 查询的服务。原生解析器需要在构建机上安装 C 编译器。若构建环境没有 C 编译器，或希望简化交叉编译，可关闭 CGO，使用内嵌的 WASM 解析器。

在仓库根目录选择一条命令执行。

```sh
# 推荐：原生解析器
CGO_ENABLED=1 go build -o eta .

# 无需 C 编译器：内嵌 WASM 解析器
CGO_ENABLED=0 go build -o eta .
```

两种构建均支持 PostgreSQL 上的全部 17 个 `/sql` 操作。使用上面的本地配置时，运行 `./eta server -c .local/config_local.yml` 启动服务。升级、权限和编译缓存配置见[自定义 SQL 接入指南](doc/modules/customsql/development.md)。

#### 在 Linux AMD64 上启用 CGO 构建 AMD64 和 ARM64 程序

同一台 AMD64 构建机可以生成两个架构的 Linux 程序，都使用原生 SQL 解析器。以下命令适用于已安装 [go.mod](go.mod) 指定 Go 版本的 Ubuntu 或 Debian AMD64 主机。

先安装本机 GCC、ARM64 交叉编译器、目标平台的 glibc 开发文件和产物检查工具。

```sh
sudo apt update
sudo apt install -y build-essential gcc-aarch64-linux-gnu libc6-dev-arm64-cross file
```

在仓库根目录执行以下命令。交叉编译时显式启用 CGO，并通过 `CC` 指定目标架构的编译器。

```sh
# Linux AMD64，本机编译
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 CC=gcc go build -o eta-amd64 .

# Linux ARM64，交叉编译
CGO_ENABLED=1 GOOS=linux GOARCH=arm64 CC=aarch64-linux-gnu-gcc go build -o eta-arm64 .

file eta-amd64 eta-arm64
```

检查 `file` 输出，两个文件都应为 64 位 ELF，`eta-amd64` 显示 `x86-64`，`eta-arm64` 显示 `ARM aarch64`。编译无需 ARM64 主机或 QEMU。验证 `eta-arm64` 能否运行时，请使用 ARM64 主机或模拟器。若产物动态链接 glibc，部署前还需确认目标系统的 glibc 版本满足程序要求。

## 架构与目录

假设要开发一套设备管理后台。你可以用 Go 定义设备实体，注册后复用查询、统计和批量写入接口。对于字段经常变化的巡检表单，可以用模板描述表结构，通过 `/data/:code` 操作记录。设备归属部门、用户可见菜单、变更通知则可以接入已有模块。

Eta 采用**模块化单体架构**。一个 `eta server` 进程装配各业务模块。模块通过实体配置、服务工厂和回调接入通用处理流程，也可以直接注册 Gin 路由。

```mermaid
flowchart TD
    Client[客户端] --> Gin[Gin 中间件]
    Gin --> Auto[实体路由]
    Gin --> Custom[模块自定义路由]
    Auto --> Controller[Controller 参数绑定与响应]
    Custom --> Handler[模块 Handler]
    Controller --> Service[默认或自定义 Service]
    Handler --> Service
    Handler --> External[对象存储 / 短信 / 外部 HTTP 服务]
    Service <--> Hooks[权限过滤 / 业务回调 / 插件]
    Service --> Builder[查询构建与数据访问]
    Builder --> DB[(本地库 / 应用库)]
    Builder --> ES[(Elasticsearch)]
    Config[EntityConfig 实体配置] -.-> Auto
    Config -.-> Service
    Config -.-> Migration[迁移器]
    Migration --> DB
```

### 从哪里读代码

| 目录 | 职责 | 建议先看 |
| --- | --- | --- |
| [cmd](cmd) | Cobra 命令、服务启动与退出 | [生命周期阶段](cmd/server/lifecycle.go)、[启动函数注册](cmd/server/lifecycle_init.go) |
| [pkg/common](pkg/common) | 配置、请求上下文、数据库适配、Redis、存储与监控 | [global](pkg/common/global) 管理应用资源，[dorm](pkg/common/dorm) 处理数据库差异和查询表达式 |
| [pkg/core](pkg/core) | 定义实体、接口契约、请求结构和通用读写流程 | [iface](pkg/core/iface)、[controller](pkg/core/controller)、[service](pkg/core/service)、[dto](pkg/core/dto) |
| [pkg/eta](pkg/eta) | 将核心能力装配成可运行的应用 | [默认实体清单](pkg/eta/datin/entity_config.go)、[中间件](pkg/eta/middleware/init.go)、[插件](pkg/eta/plugin/init.go)、[迁移器](pkg/eta/migrator) |
| [pkg/module](pkg/module) | 各业务领域的模型、服务、回调和专用接口 | [模块初始化清单](pkg/module/init.go) |
| [.devcontainer](.devcontainer) / [deploy](deploy) | 容器开发环境与打包 | [开发环境编排](.devcontainer/docker-compose.yml)、[镜像构建文件](deploy/docker/Dockerfile) |

### 启动时发生了什么

从 [main.go](main.go) 进入 `server` 命令后，框架按 `Stage` 数值从小到大执行。阅读源码时要看阶段编号，函数在文件中的排列顺序不代表实际执行顺序。

| 阶段 | 工作内容 |
| --- | --- |
| 0–20 | 加载配置，注册全局插件，创建应用并初始化 Gin、数据库和 Redis 等资源 |
| 30–50 | 按顺序安装中间件，注册校验器、实体配置和默认设置 |
| 60–70 | 根据实体配置生成路由，再由各模块的 `InitModule` 增加业务回调和专用接口 |
| 80–90 | 注册迁移回调，执行本地库迁移，处理 schema、类型、函数及实体表 |
| StartServer | 启动监控和业务 HTTP 服务，监听退出信号 |

## 实体与数据库

### 一份配置如何串起接口与表

以字典为例。下面节选自 [entity_config.go](pkg/eta/datin/entity_config.go)，省略了外层列表。

```go
iface.EntityConfig{
    Namespace: NS, Name: "eta_dict", Migrate: true,
    ControllerConfig: iface.ControllerConfig{BaseUrl: "/dict"},
    ServiceConfig:    iface.ServiceConfig{ServiceType: reflect.TypeOf(dict_srv.Service{})},
    Table:            entity.Table{EntityType: reflect.TypeOf(dict.Dictionary{})},
}
```

- `Name` 是注册名。组合事务用它标识实体，HTTP 客户端使用 `BaseUrl`。
- `EntityType` 指向 [Dictionary](pkg/module/dict/entity.go)，其字段标签定义 JSON 和数据库列的映射。`DefaultColumns` 与 `MustColumns` 决定默认列和必须保留的列。
- `ServiceType` 指定 [字典服务](pkg/module/dict/dict_srv/service.go)。未指定专用服务时，[服务工厂](pkg/core/service/factory.go) 会使用 `DefaultService`。
- `Migrate` 决定实体是否参与常规迁移，`DisableApi` 可以关闭自动路由。历史表等内部实体可以保留迁移能力，同时不公开通用接口。

### 静态实体与动态模板

| | Go 实体 | 动态模板 |
| --- | --- | --- |
| 结构定义 | Go 结构体与字段标签 | 模板的 `table` 字段保存表定义 |
| 寻址方式 | 注册名、表名或路由前缀 | 模板 `code` |
| 示例 | `POST /dict/query` | `POST /data/inspection/query` |
| 适用场景 | 需要编译期类型和专用业务逻辑 | 多个表单共用处理流程，字段随配置变化 |

[配置解析器](pkg/eta/ecf/entity_config.go) 先查已注册实体，未命中时再从当前应用库按编码加载模板，并合并表级设置。定义模板时应避免与已有注册名冲突。模板字段到 Go 类型的转换见 [dynamicstruct.go](pkg/module/template/dynamicstruct.go)。

### 本地库与应用库

**本地库**保存应用、用户等平台数据。启动时执行 [MigrateLocal](pkg/eta/migrator/migrator_local.go)，应用表为空时，[迁移回调](pkg/module/app/app_srv/callbacks_migrate.go) 会创建默认应用。

**应用库**承载字典、部门等业务数据。应用记录中的数据库配置决定连接目标。实体的 [Located](pkg/core/entity/table.go) 标识决定表归属，未设置时默认属于应用库。`LocatedLocal` 表示本地库，`LocatedAll` 表示两边都需要。迁移清单按 `Order` 从高到低排序。

已有应用新增业务表后，可以由有权限的管理员调用 `POST /app/migrate`。以下请求仅对指定应用执行关系数据库迁移，请先替换应用 ID。

```json
{
  "app_ids": ["your-app-id"],
  "dbs": ["db"]
}
```

> **迁移范围**　[应用服务](pkg/module/app/app_srv/service.go) 在 `app_ids` 为空时会加载全部应用。[应用迁移器](pkg/eta/migrator/migrate_app.go) 在 `dbs` 为空时会进入数据库和 Elasticsearch 两条迁移流程。只需更新一个应用时，请明确传入两项。

## 接口实战

以下业务请求使用 `Content-Type: application/json`，假定客户端已登录、选定目标应用并具备相应权限。示例只展示方法、路径和请求体。健康检查成功后，还需确认目标应用已经完成迁移。

### 通用接口约定

[路由注册器](pkg/core/controller/registry.go) 在实体的 `BaseUrl` 下注册以下 **POST** 接口。表中列出默认集合，具体实体可限制方法。以 `/dict` 为例，详情路径为 `POST /dict/detail/:id`，其中 `:id` 替换为记录 ID。

| 操作 | 路径后缀 | 主要参数 |
| --- | --- | --- |
| 新增、更新、删除 | `/create`、`/update`、`/delete` | [data、conflict](pkg/core/dto/modify.go) |
| 条件更新、删除 | `/update_by_filters`、`/delete_by_filters` | `filters` 限定范围，更新时提供 `data` |
| 分页、详情、计数 | `/query`、`/detail/:id`、`/count` | [columns、filters、order_by、page_num、page_size](pkg/core/dto/retrieve.go) |
| 分组统计 | `/aggregate` | [group_columns、aggregate_columns、having](pkg/core/dto/aggregate.go) |
| 分区查询 | `/partition` | `partition_columns`、`distinct` |
| 导入、导出预留接口 | `/import`、`/export` | 默认处理器尚未实现，详见[任务说明](doc/modules/task/readme.md) |

`/list` 是用户、部门、字典等模块自行发布的接口。新实体默认提供 `/query`，需要列表专用逻辑时再注册 `/list`。

### 例一　查询证件类型

[默认字典](pkg/module/dict/dict_srv/init_common.go) 中包含“居民身份证”“外交护照”等记录。向 `POST /dict/query` 提交以下请求，按 ID 升序读取第一页，并要求返回总数。

```json
{
  "columns": ["id", "category", "name"],
  "filters": [
    {"column": "category", "operator": "=", "value": "证件类型"}
  ],
  "order_by": [{"column": "id", "asc": true}],
  "page_num": 1,
  "page_size": 10,
  "auto_count": true
}
```

[通用响应](pkg/core/controller/process.go) 的外层包含 `code`、`success`、`message` 和 `result`。读取列表时看 `result.data`，计数看 `result.total`。部分零值字段会被省略，实体也可能补入必需列。下面只展示响应中的一条记录，便于识别字段层级。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "data": [
      {"id": "409618008877570500", "category": "证件类型", "name": "居民身份证"}
    ]
  }
}
```

### 例二　按字典分类统计条数

向 `POST /dict/aggregate` 提交以下请求。每个 `category` 对应一组，`item_count` 是计数结果的别名。需要缩小统计范围时，同样可以传入 `filters`。

```json
{
  "group_columns": ["category"],
  "aggregate_columns": [
    {"column": "id", "agg_func": "count", "alias": "item_count"}
  ]
}
```

### 例三　获取部门树

向 `POST /department/list` 提交以下请求。部门模块在 [初始化时](pkg/module/dept/dept_srv/init.go) 为列表注册了授权回调，并通过 [TreeResult](pkg/eta/plugin/plugin_tree/plugin_tree.go) 处理树形结果。

```json
{
  "with_tree": true,
  "columns": ["id", "parent_id", "name"]
}
```

`with_tree` 控制结果如何组织，`recursive_filters` 用于指定递归查询的起点。前者依赖实体实现树接口并注册相应回调。普通平表仅传 `with_tree` 不会自动获得父子关系。

### 一次查询在服务端如何执行

以 `POST /dict/query` 为例，排查问题时可以沿这条路径逐层定位。

1. [中间件](pkg/eta/middleware/init.go) 按顺序处理请求标识、身份、接口权限、表配置、操作日志和传输加解密等事项。
2. [Controller](pkg/core/controller) 将 JSON 绑定到请求对象。分页、条件、聚合和写入字段组合在 [dto.Param](pkg/core/dto/param.go) 中。
3. [服务工厂](pkg/core/service/factory.go) 根据注册配置选择服务。字典服务嵌入 `DefaultService`，通用查询逻辑位于 [service_retrieve.go](pkg/core/service/service_retrieve.go)。
4. 服务调用授权与查询回调，结合 [查询构建器](pkg/core/builder) 和 [数据库适配层](pkg/common/dorm) 读取数据。字典的专用回调在 [dict_srv](pkg/module/dict/dict_srv/init.go) 注册。
5. Controller 将处理结果包装为统一响应。若请求失败，可先查看 HTTP 状态和 `message`，再结合服务日志排查。

## 功能模块

下面按业务使用顺序介绍模块。路径前缀可结合上面的通用接口表阅读，专用接口单独标出。完整的实体和自定义路由入口分别见 [实体注册表](pkg/eta/datin/entity_config.go) 和 [模块注册表](pkg/module/init.go)。

### 应用、用户与权限

| 模块 | 典型用法 |
| --- | --- |
| [应用](pkg/module/app) | 用 `/app/query` 查看应用，维护各应用数据库配置。变更业务表结构后，通过 `/app/migrate` 迁移目标应用。 |
| [登录](pkg/module/user/login) | 账号登录用 `POST /oauth2/login`，授权码登录用 `POST /oauth2/login_by_code`。需要验证码时查看 `/captcha/image_code` 和 `/captcha/sms_code`。 |
| [用户](pkg/module/user) | 用 `/user/current` 读取当前用户，`/user/list` 获取用户列表，`/user/set_current_dept` 切换当前部门。 |
| [部门](pkg/module/dept) | 维护 `/department` 的上下级关系，通过 `/user2dept` 关联成员。组织选择器可使用上面的部门树请求。 |
| [角色与授权](pkg/module/authorize) | 用 `/user2app` 关联用户和应用，`/role` 定义角色，`/user2role` 分配角色，再结合 `/permission` 和 `/auth2role` 配置授权关系。 |
| [菜单](pkg/module/menu) | 后台维护 `/menu`，客户端用 `/menu/my_menu` 获取当前用户菜单。接口调用权限由 `ApiCallAuth` 中间件参与检查。 |
| [操作日志](pkg/module/optlog) | 通过 `/optlog/query` 查询操作记录。想了解哪些请求会记录日志，查看中间件入口 `optlog.Log`。 |

### 表单、配置与业务数据

**动态表单**适合巡检记录这类结构可变的数据。以模板编码 `inspection` 为例，下面三步分别对应定义、写入和读取。

1. 通过 `/template` 维护[模板](pkg/module/template/entity.go)，填写 `code`、`title`、`status` 和 [table 定义](pkg/core/entity/table.go)。模板创建时的字段处理见 [创建回调](pkg/module/template/template_srv/service_callbacks_create.go)。
2. 模板就绪且业务表已创建后，向 `POST /data/inspection/create` 提交符合模板字段的记录。模板定义保存在 `/template`，每次巡检的实际数据走 `/data/inspection`。
3. 向 `POST /data/inspection/query` 提交分页条件，也可以用 `/data/inspection/aggregate` 做统计。修改字段前先查看 [更新回调](pkg/module/template/template_srv/service_callbacks_update.go) 对表结构变更的处理。

| 模块 | 典型用法 |
| --- | --- |
| [字典](pkg/module/dict) | 通过 `namespace` 区分产品，`category` 区分选项集，`parent_id` 表达层级。用 `/dict/list` 读取选项，`/dict/tree_delete` 会递归处理子节点。 |
| [设置](pkg/module/setting) | 用 `namespace`、`category` 和 `name` 标识配置项，`content` 存放 JSON 内容。表级配置会参与实体配置合并。 |
| [名称查询](pkg/module/namer) | 列表只保存 ID 时，向 `POST /id_name` 提交 `namespace` 和 `ids` 批量查询名称。 |
| [组合事务](pkg/module/integration) | 多个写操作通过 `POST /integration/transaction` 一次提交。`items` 每项包含 `command`、`entity_code`、`param`。有先后依赖时设置 `order: true`。 |
| [任务](pkg/module/task/entity.go) | 导入导出场景可从任务记录读取 `status`、`processed_count`、`total` 和 `fail_count`，再通过 `file_path` 或 `fail_file_path` 定位文件。 |

### 存储、消息与外部系统

| 模块 | 典型用法 |
| --- | --- |
| [对象存储](pkg/module/storage) | 配置存储后，通过 `POST /storage/pre_sign/upload` 获取上传预签名，通过 `/storage/pre_sign/download` 获取下载预签名。服务端也提供文件上传、下载与对象列表接口。 |
| [变更订阅](pkg/module/subscribe) | 在 `/subscriber` 中配置目标表 `target`、回调 `url` 与请求头。数据变更后，可从 `/publish` 查看推送状态、响应和次数。 |
| [短信](pkg/module/sms) | 配置短信服务后，通过 `/sms/send_verify_code` 发送验证码。短信任务和接收目标分别对应 `/sms_task`、`/sms_target`。 |
| [请求转发](pkg/module/forward) | 通过 `/forward/` 下的厂商标识与后续路径分发请求。新增对接方时从 [转发入口](pkg/module/forward/forward_srv/init.go) 跟踪处理逻辑。 |
| [传输加密](pkg/module/security) | 客户端接入时查看 `/security/public_key`、`/security/update_transfer_key` 与[传输加密说明](doc/modules/security/readme.md)。 |
| [缓存](pkg/module/cache) | 运维排查时可通过 `/cache/scan` 和 `/cache/detail/:key` 查看缓存。写入和删除会改变运行状态，应限制管理接口的访问范围。 |
| [索引重建](pkg/module/reload) | 接入 Elasticsearch 后，`/reload/db2es` 提供从数据库重新加载数据的入口。连接检查可用 `GET /health?middleware=es`。 |

仓库还包含 [WebSocket 示例模块](pkg/module/ws_api)。当前 [InitModules](pkg/module/init.go) 未调用其初始化函数，因此默认启动时不能直接使用该模块声明的 `/ws/push` 路由。

## 扩展开发

### 实战　增加一个设备模块

假定每个应用单独维护设备，初版只需要设备名称和通用读写接口。下面两处改动演示如何接入默认服务。代码仅用于说明，仓库未内置设备模块。

**第一步，定义实体。** 新建 `pkg/module/device/entity.go`。嵌入 `BaseEntity` 复用公共字段，表名方法同时处理框架读取逻辑表名和 GORM 应用命名规则两种情况。

```go
package device

import (
    "github.com/davycun/eta/pkg/core/entity"
    "gorm.io/gorm/schema"
)

type Device struct {
    entity.BaseEntity
    Name string `json:"name" gorm:"column:name" binding:"required"`
}

func (Device) TableName(namer schema.Namer) string {
    const table = "demo_device"
    if namer == nil {
        return table
    }
    return namer.TableName(table)
}
```

**第二步，注册实体。** 在 [entity_config.go](pkg/eta/datin/entity_config.go) 导入 `github.com/davycun/eta/pkg/module/device`，将下列元素加入 `entityConfig()` 返回的切片。

```go
{
    Namespace: "demo",
    Name:      "demo_device",
    Migrate:   true,
    ControllerConfig: iface.ControllerConfig{BaseUrl: "/device"},
    Table: entity.Table{
        EntityType: reflect.TypeOf(device.Device{}),
        Located:    entity.LocatedApp,
    },
},
```

**第三步，验证。** 若配置了 `server.router_pkg`，确保其中包含 `demo`。重新启动后，按前文步骤迁移目标应用，并为测试用户配置访问权限。用 `POST /device/query` 提交以下请求，空表应能正常完成查询。

```json
{
  "columns": ["id", "name"],
  "page_num": 1,
  "page_size": 10
}
```

如果遇到 404，先检查启动日志中的注册错误、命名空间和路由前缀。如果提示业务表不存在，检查当前应用的连接、schema 和应用迁移结果。[路由注册](pkg/eta/router/init.go) 和[表迁移](pkg/eta/ecf/entity_config.go) 分属不同阶段，能匹配路由并不意味着表已创建。

### 什么时候需要写额外代码

| 需求 | 扩展方式 | 仓库示例 |
| --- | --- | --- |
| 写入前补字段、更新后刷新缓存 | 用 `hook.AddModifyCallback`，根据操作类型和回调位置执行 | [模板写入](pkg/module/template/template_srv/service_callback.go) |
| 查询后组装树形结果 | 用 `hook.AddRetrieveCallback`，把改变结果结构的回调放在后面 | [部门树](pkg/module/dept/dept_srv/init.go) |
| 某个方法需要专门的权限处理 | 用 `hook.AddAuthCallback`，通过 `Methods` 限定作用范围 | [部门列表授权](pkg/module/dept/dept_srv/init.go) |
| 需要专有业务动作 | 嵌入 `service.DefaultService`，配置 `ServiceType`，用 `controller.Publish` 发布方法 | [字典子树删除](pkg/module/dict/dict_srv/init.go) |
| 需要与实体无关的路径 | 在模块初始化函数中直接注册 Gin 路由 | [组合事务](pkg/module/integration/router.go) |
| 建表后创建索引或初始化数据 | 注册 `migrate.AddCallback` 或实现实体的 `AfterMigrator` | [模板索引](pkg/module/template/template_srv/init.go)、[默认字典](pkg/module/dict/entity.go) |

新增模块初始化函数后，记得在 [module.InitModules](pkg/module/init.go) 中调用。实体要在 `InitData` 阶段注册，因为生成通用路由的阶段早于 `InitModules`。

### 全局插件与模块回调

[插件入口](pkg/eta/plugin/init.go) 用 `hook.CallbackForAll` 注册跨实体逻辑，包括权限过滤、查询参数加密、签名校验、几何结果处理、ES 同步和变更推送。实际行为还取决于实体设置、操作类型和外部服务配置。

为单个实体扩展逻辑时，可以参考下面的字典回调。它在查询完成后重组结果，设置较大的 `Order` 是为了让依赖原始列表的回调先执行。

```go
hook.AddRetrieveCallback(constants.TableDictionary,
    plugin_tree.TreeResult[dict.Dictionary](),
    func(option *hook.CallbackOption) {
        option.Order = 10000
    },
)
```

## 测试与诊断

先运行独立测试。以下用例只使用本地临时目录。

```sh
go test ./pkg/common/storage -run '^TestStorageLocalStream$' -count=1
```

集成测试使用 [common/http_tes](pkg/common/http_tes)。按[快速开始](#快速开始)准备好 `.local/config_local.yml` 和依赖后，直接运行以下命令。测试会在进程内初始化 Gin 和数据库迁移，通过 httptest 调用路由，无需单独运行 `go run . server`。

```sh
go test ./pkg/common/http_tes -run '^TestHealthDependencies$' -count=1
```

[配置加载器](pkg/common/http_tes/config.go) 从测试工作目录向上查找到 Go 模块根目录。即使使用 `-run`，导入 http_tes 的测试包仍会执行初始化。业务用例可能依赖测试账号、应用、权限或外部服务，确认环境隔离后再按需运行 `go test -p 1 ./... -count=1`。测试编写规范见 [eta-testing](.agents/skills/eta-testing/SKILL.md)。

按示例配置启动后，可通过 [expvar](http://127.0.0.1:6060/debug/vars) 查看运行指标，通过 [pprof](http://127.0.0.1:6060/debug/pprof/) 分析性能。服务和监控端口默认监听所有网络接口，请限制监控端口的访问范围。

如果接入 Elasticsearch，可参考 [Go 客户端连接文档](https://www.elastic.co/guide/en/elasticsearch/client/go-api/current/connecting.html) 配置 CA 证书或证书指纹。

## 参与贡献

欢迎通过 [Issues](https://github.com/davycun/eta/issues) 报告问题或讨论功能。反馈问题时请附上 Go 版本、数据库类型、复现步骤和脱敏后的错误日志。提交 Pull Request 时，请说明变更目的和验证方式。
