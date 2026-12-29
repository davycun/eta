# 自定义 SQL 技术设计

Eta 在 pkg/module/init.go 调用 customsql.InitModule，通过 Gin 注册 [17 个专用操作](api.md)。[四个实体](database.md) 嵌入 BaseEntity，由 EntityConfig 注册至 APP 库，统一迁移。禁用通用 CRUD，防止绕过版本与权限检查。控制器使用 controller.Success 和 controller.Fail，文件下载直接写 XLSX。仅支持 PostgreSQL。路由和实体初始化不受 CGO 开关影响。解析器 pg_query_go/v6 v6.1.0 使用 BSD 三条款，分发保留许可证与底层组件声明。

Template 公共授权当前固定返回 true。联调时另查当前 APP 就绪模板、物理名唯一性、创建者和 Read 授权。正式函数接入并验证前不开放生产菜单。

受控条件展开后参数化，解析单条 SELECT。限定语法节点、函数、运算符及来源，物理表强制绑定当前 APP schema，使用同一语法树生成执行文本。拒绝不能判定的来源。权限函数按请求批量判断。只读事务限制搜索路径、时间和资源，按有序结果分页，额外计数按需开启。默认每页 1000、上限 10000、超时 30 秒、响应 8 MiB、进程并发 8。使用受限 PostgreSQL 账号。

菜单控制入口，资源使用现有角色关联。创建者管理本人定义，Usage 执行，Read 查源码，Edit 编辑，Delete 删除，发布回滚另核接口。缓存只对已发布版本生效，重新鉴权后按 APP、用户、上下文、参数与版本隔离。异步导出独立受限，重新验权。日志仅记元数据，保留 30 天。停用时撤销入口，不删除用户数据。

## 架构和职责

```mermaid
flowchart LR
    A[工作台或 AI 客户端] --> B[Eta 登录和菜单中间件]
    B --> C[SQL 专用控制器]
    C --> D[当前 APP 会话]
    D --> E[目录和版本服务]
    D --> F[条件展开和语法树校验]
    F --> G[模板授权]
    G --> H[只读执行器]
    G --> I[导出任务]
    I --> H
    E --> J[(APP 数据库)]
    H --> J
```

| 代码入口 | 职责 |
| --- | --- |
| [模块装配](../../../pkg/module/init.go) 和 [路由](../../../pkg/module/customsql/init.go) | 跳过通用加载表和原始请求日志，注册独立菜单操作 |
| [控制器](../../../pkg/module/customsql/controller.go) 和 [请求模型](../../../pkg/module/customsql/dto.go) | 限制请求体，派发操作并记录脱敏状态 |
| [会话](../../../pkg/module/customsql/service.go) | 获取 APP、当前用户与部门、角色、资源授权及上下文参数 |
| [目录和版本](../../../pkg/module/customsql/store.go) | 管理草稿、发布快照、目录、读取权限和历史 |
| [编译](../../../pkg/module/customsql/compile.go) 和 [执行](../../../pkg/module/customsql/run.go) | 用户输入仅作为值绑定，按同一棵语法树验证来源并生成 SQL |
| [导出](../../../pkg/module/customsql/export.go) | 冻结本次语句，重新鉴权后复用通用工作簿写入能力 |

## 即时查询

```mermaid
sequenceDiagram
    participant C as 调用者
    participant S as SQL 服务
    participant P as PostgreSQL
    C->>S: query 携带 SQL、参数和分页
    S->>S: 编译并校验表和菜单
    S->>P: 开启可重复读的只读事务
    opt count 为 true
        S->>P: 对原查询结果计数
    end
    S->>P: 外层限制条数及偏移
    P-->>S: 列名和行
    S-->>C: 实际页码、页长与结果
```

计数和读取共享快照，保留内层 LIMIT 对统计的影响。不同页请求各自开启事务，期间业务数据变更可能导致翻页变化。处理器先取得进程内执行名额，满额立即返回 429。事务将搜索路径限制到 pg_catalog、pg_temp，锁等待上限 3 秒。读取失败丢弃当前结果并释放名额。

## 动态条件与参数

```mermaid
flowchart TD
    A[扫描 PostgreSQL 词法单元] --> B{条件指令}
    B -->|保存或发布| C[保留所有条件片段]
    B -->|运行| D[依据参数和父条件决定保留片段]
    C --> E[命名参数转换为位置占位符]
    D --> E
    E --> F[解析单条 SELECT]
    F --> G{语法节点和来源受支持}
    G -->|是| H[绑定 APP schema 并生成执行文本]
    G -->|否| I[拒绝执行]
```

扫描器区分字符串和注释，条件栈维护嵌套范围。保存时验证所有片段同时展开的语句，运行时仍须校验实际分支。作者需要保证每个组合语法成立。见[条件与授权](api.md#条件与授权)。

## 权限与隔离

```mermaid
flowchart TD
    A[登录及操作菜单] --> B{预定义查询}
    B -->|是| C[按 APP 和 ID 或 code 取定义]
    C --> D[校验创建人或对应资源权限]
    D --> E[提取本次物理表]
    B -->|即时查询| E
    E --> F{所有表均唯一、就绪且可读}
    F -->|是| G[允许访问结果]
    F -->|否| H[拒绝]
```

任一授权步骤失败均停止。调试需要 Edit，查看历史需要 Read。查询定义的 Usage 不能替代表权限。正式 Template 函数仍待联调，需验证撤权和跨 APP 同名表后再开放。

## 发布和回滚

```mermaid
flowchart LR
    A[编辑草稿] --> B[保存不改变发布指针]
    B --> C[发布时复制草稿]
    D[回滚选择历史快照] --> E[复制快照并记录来源]
    C --> F[事务内插入新版本并更新指针]
    E --> F
    F --> G[执行读取新版本]
```

写操作以 APP 为单位获取 PostgreSQL 事务级 advisory lock，避免并发移动目录造成孤儿节点。已有定义再按行锁定。快照和版本指针共同提交，失败时保留旧版本。回滚保留草稿，后续发布前需核对草稿内容。

## 查询缓存

```mermaid
flowchart TD
    A[重新鉴权] --> B{发布版、TTL 为正且不含 ctx.now}
    B -->|否| C[执行只读查询]
    B -->|是| D{键匹配且未过期}
    D -->|是| E[返回缓存并标记命中]
    D -->|否| F[查询成功后写缓存]
```

键包含 APP、schema、用户、部门、角色、定义 ID、版本、生成的语句、绑定值和分页选项。进程最多缓存 16 项，满时淘汰一项。发布和回滚使用新版本键，业务表写入不会主动刷新旧结果。强实时场景关闭缓存。

## 异步导出

```mermaid
sequenceDiagram
    participant C as 调用者
    participant S as SQL 服务
    participant W as 后台任务
    C->>S: export
    S->>S: 校验来源并固定版本、参数和语句
    S-->>C: 任务 ID
    S->>W: 复制上下文并重新鉴权
    W->>W: 单次只读查询流式写入 XLSX
    loop 处理中
        C->>S: progress
        S-->>C: 校验归属和当前权限后返回状态
    end
    C->>S: download
    S-->>C: 再次校验后发送文件
```

进程内最多保留 32 个任务。失败清理临时目录，完成或失败一小时后删除任务。进程异常退出可能遗留文件，部署时需要受限临时目录和清理策略。重启后需重新提交。停用时先撤销菜单并等待在途任务结束，保留定义和历史。服务内部会话与执行器不提供下游直接调用，集成方式见[开发指南](development.md)。

## 编译复用与构建选择

dispatch 校验操作后，prepare 读取已发布版本，execute 及按 ID 或 code 导出才复用编译。save、直接查询和调试走完整编译。按 APP、连接池、schema、定义、版本和 SQL 隔离词法结果，再按展开后的参数化文本区分分支与数组长度。每次重新绑定，allow 仍校验全部表，之后才可 run 或 submit。仅缓存不可变结构，规则随进程更新。在同一次模板授权查询中读取模板 ID、行 xmin、pg_class 和 pg_attribute 的目录版本核对来源，版本变化或无法核实时重新编译。容量和并发均受限，关闭编译缓存不影响结果缓存。

两种构建共用 AST 策略。WASM 调用串行复用运行时，执行和等待总数最多 8。原生走 CGO，无 CGO 使用内嵌 WASM。解析失败拒绝执行，禁止将原始 SQL 直接交给数据库。
