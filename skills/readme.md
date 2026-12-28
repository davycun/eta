# Eta 前端开发 Skills

- [eta-sql](eta-sql/SKILL.md) 用于已启用 SQL 模块的多表报表、预定义查询与导出。

让 Codex 或 Claude Code 在你的前端仓库中使用 Eta 作为后端。每个 `eta-*` 目录都是独立技能，包含触发描述、接入流程、请求示例和联调注意事项。可以只安装一个，也可以组合使用。

**从零做业务页面，先装 [eta-template](eta-template/SKILL.md)。** 它自带[巡检建表指南](eta-template/references/readme.md)、[接口参考](eta-template/references/api.md)、[Fetch 示例](eta-template/references/client.md)、[建表与登记脚本](eta-template/scripts/provision.mjs) 和 [动态表客户端](eta-template/assets/eta-table.mjs)，不依赖其余技能。已有表只开发页面时选 [eta-data](eta-data/SKILL.md)。

安装 eta-data、eta-template、eta-user、eta-dict、eta-dept、eta-role、eta-app、eta-authorize、eta-setting 或 eta-stats 时，安装器同时复制 eta-api 及其通用接口和 Filters 参考。已存在的技能仍会跳过，请自行核对版本。

## 文档来源

独立维护每个 SKILL.md 的任务选择、操作流程和脚本。正式模块说明由 [doc/modules](../doc/modules/readme.md) 维护，构建脚本同步选中的参考页，安装后只需读取包内 references。修改生成页请先修改来源，再执行 ./openapi/build.sh。

## 安装到前端项目

目标目录是你开发页面的项目根目录。安装器使用 Python 3 标准库，只复制技能，不连接 Eta，不配置账号，也不执行建表。已有同名目录会跳过。

```sh
git clone https://github.com/davycun/eta.git
cd eta
# 替换为已经存在的前端项目路径
FRONTEND="$HOME/projects/my-frontend"

# 三种方式任选一种
python3 skills/install.py codex "$FRONTEND" eta-template
python3 skills/install.py claude "$FRONTEND" eta-template eta-login eta-dict
python3 skills/install.py both "$FRONTEND" all
```

使用 pyenv 和 uv 时，也可以指定当前解释器运行独立安装器。安装 Skill 不需要下载文档生成依赖。

```sh
uv run --no-project --python "$(pyenv which python)" --no-python-downloads skills/install.py both "$FRONTEND" eta-template eta-drive eta-file
```

Windows 可以在 PowerShell 中执行以下命令。

```powershell
py -3 skills/install.py both "D:\projects\my-frontend" eta-template eta-client eta-login
```

### 手动安装

没有 Python 时，直接将需要的整个技能目录复制到对应位置。保留目录名、SKILL.md 以及内部附带的 assets 和 references。不要把外层 skills 目录再嵌套一层。

| 工具 | 前端项目内路径 | 显式调用 |
| --- | --- | --- |
| [Codex](https://developers.openai.com/codex/skills/) | `.agents/skills/eta-template/SKILL.md` | `$eta-template` |
| [Claude Code](https://code.claude.com/docs/en/skills) | `.claude/skills/eta-template/SKILL.md` | `/eta-template` |

安装后在前端项目里新开会话。先让助手“列出 eta-template 附带的文件和建表请求格式，不连接服务”。如果找不到技能，检查启动目录、目录层级和 SKILL.md 大小写。更新时先比较和备份已有目录，再用新版替换。卸载时移走对应工具目录中的目标技能。之前生成的业务代码和远程数据不受影响。

## 第一次使用 Eta 保存业务数据

安装后只需要描述业务需求。AI 根据字段和用途设计模板，先检查当前项目的 `.eta/tables/` 和已有 API，再查询远端。缺少连接信息时，它会请你提供 API 根地址、账号、密码和目标应用。账号需有查询模板、创建模板及读取相关业务表的权限。模板默认 private，公开问卷须显式指定 type 为 public，匿名提交说明见 [eta-template](eta-template/SKILL.md)。

在启动 AI 工具的本地终端配置以下变量。地址包括服务的实际 API 前缀，不包含 /oauth2/login。脚本支持 HTTPS 和本机回环 HTTP。以下示例适用于 Bash 或 Zsh。

```sh
export ETA_API_URL='http://127.0.0.1:8080'
export ETA_USERNAME='your-account'
export ETA_APP_ID='your-app-id'
printf 'Eta password: '
read -rs ETA_PASSWORD
export ETA_PASSWORD
printf '\n'
```

密码在终端隐藏输入。不要将密码粘贴到聊天、写进项目文件或改成 VITE_、NEXT_PUBLIC_ 等浏览器可见变量。从该终端启动工具，并确认工具允许脚本读取相应变量。使用完后退出工具，执行 `unset ETA_PASSWORD`。若使用 IDE 或桌面客户端，请通过对应的本地环境设置提供这些值。

不知道应用 ID 时先省略 ETA_APP_ID，让 AI 执行 discover 读取该账号实际登录的默认应用，核对后再为 apply 指定该 ID。脚本使用 Node.js 20+，普通 JSON 协议。需要专用加密的环境应复用项目的协议客户端。

### 第一次需求

Codex 用 `$eta-template`，Claude Code 用 `/eta-template`。例如：

```text
$eta-template
给当前项目做维修工单功能。用户可以提交标题、状态和优先级，
刷新后仍能查到记录，支持修改和删除。
使用当前配置的 Eta 开发应用，可以创建缺失的表，不改已有表结构。
请自行确定表编码并记录在项目中。
```

AI 负责准备模板定义及初始化计划，通过 /oauth2/login 登录，查重并按需调用 /template/create。成功回查后会生成类似 `.eta/tables/repairs.json` 的登记文件。它保存业务用途、目标指纹、模板 ID、真实 code 和字段定义。这个文件留在项目本地，安装或升级技能不会覆盖。公开仓库请忽略 .eta/，仅提交脱敏的业务模型和 code。若要使用另一个环境，先核对应用映射，脚本遇到指纹不匹配会停止。

### 后续需求

在同一前端项目中打开新会话，甚至更换另一种 AI 工具，只需提出业务需求。

```text
给首页增加未处理工单数，点击后打开过滤好的工单列表。
```

助手应通过业务用途找到原表，再从 definition.code 构建统计和列表请求。若实际编码为 repair_order，接口就是 /data/repair_order/count 和 /data/repair_order/query。无需重新告诉它表名。

为提高新会话自动选中技能的概率，可将以下约定放进前端项目现有的 AGENTS.md 或 CLAUDE.md。实际触发由工具决定，未自动命中时显式调用技能。

```text
这个项目使用 Eta 作为后端。凡是需要持久化、读取或统计业务数据，
先使用 eta-template，检查 .eta/tables/*.json 和已有 /data/ 调用。
沿用已登记的 definition.code。新建或接管远端表后记录用途和编码。
```

### 初始化命令速查

在前端项目根目录执行，Claude Code 将 .agents 换成 .claude。计划格式见 [eta-template](eta-template/SKILL.md)。这些命令通常由 AI 代为执行。

```sh
SCRIPT=.agents/skills/eta-template/scripts/provision.mjs
node "$SCRIPT" discover '*' 1
node "$SCRIPT" describe repair_order
# 接管已有表，远端只读
node "$SCRIPT" adopt repair.plan.json
# 或允许创建缺失的表
node "$SCRIPT" apply repair.plan.json
# 后续按业务键核验
node "$SCRIPT" verify repairs
```

### 验收时核对什么

- `POST /template/query` 先按编码查重。只在目标应用确认不存在时才调用 `POST /template/create`。初始化第二次运行不能重复建表。
- 页面调用 `/data/repair_order/query` 等业务接口。只有管理员初始化流程需要管理模板。常规 CRUD 不执行全应用迁移。
- ID 保持字符串。更新和删除保留最新的 updated_at。发生写入超时先查回，避免重复提交。
- 技能是供 AI 使用的开发说明。安装技能不会部署后端、授予权限或自动启用短信、ES 和 WebSocket。

## 按任务选择技能

### 前端基础

- [eta-client](eta-client/SKILL.md)　Eta HTTP 客户端
- [eta-api](eta-api/SKILL.md)　实体增删改查与统计
- [eta-stats](eta-stats/SKILL.md)　统计、分组与窗口查询
- [eta-integration](eta-integration/SKILL.md)　组合事务

### 动态业务

- [eta-template](eta-template/SKILL.md)　用 Eta 实现业务表与页面
- [eta-data](eta-data/SKILL.md)　动态数据与巡检记录
- [eta-dict](eta-dict/SKILL.md)　数据字典
- [eta-setting](eta-setting/SKILL.md)　应用设置
- [eta-namer](eta-namer/SKILL.md)　批量解析名称

### 用户与权限

- [eta-login](eta-login/SKILL.md)　登录与会话
- [eta-captcha](eta-captcha/SKILL.md)　图形验证码与短信登录
- [eta-third](eta-third/SKILL.md)　第三方登录
- [eta-app](eta-app/SKILL.md)　应用与成员
- [eta-user](eta-user/SKILL.md)　用户与个人中心
- [eta-dept](eta-dept/SKILL.md)　部门与组织树
- [eta-role](eta-role/SKILL.md)　角色与用户关系
- [eta-authorize](eta-authorize/SKILL.md)　数据权限与资源授权
- [eta-menu](eta-menu/SKILL.md)　菜单、新页签链接、页面与功能点

### 文件与集成

- [eta-file](eta-file/SKILL.md)　文件上传、断点续传及业务附件
- [eta-drive](eta-drive/SKILL.md)　目录管理、搜索、共享、权限维护、上传续传、限时访问、复制和删除
- [eta-storage](eta-storage/SKILL.md)　文件与对象存储
- [eta-forward](eta-forward/SKILL.md)　外部接口转发
- [eta-sms](eta-sms/SKILL.md)　业务短信与发送记录
- [eta-subscribe](eta-subscribe/SKILL.md)　变更订阅与推送记录
- [eta-ws](eta-ws/SKILL.md)　WebSocket 消息（可选）
- [eta-security](eta-security/SKILL.md)　传输加密接口

### 运维与诊断

- [eta-migration](eta-migration/SKILL.md)　应用迁移与数据库归属
- [eta-reload](eta-reload/SKILL.md)　数据库到 Elasticsearch 的同步
- [eta-cache](eta-cache/SKILL.md)　缓存管理
- [eta-optlog](eta-optlog/SKILL.md)　操作日志
- [eta-task](eta-task/SKILL.md)　异步导入导出、任务进度和结果下载

## 本地验证

在 Eta 仓库根目录使用 Node.js 20 或更高版本运行 `node --test skills/tests/template.test.mjs skills/tests/provision.test.mjs`。测试使用模拟 API，覆盖重复初始化、结构冲突与 CRUD 请求体。真实权限、数据库方言和服务端回调需要在目标应用另行验证。
