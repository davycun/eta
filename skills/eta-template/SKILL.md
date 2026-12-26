---
name: eta-template
description: 在使用 Eta 的项目中，凡是新功能需要持久化、跨页面共享、跨会话查询或修改业务数据时使用。即使用户没提表、模板或 CRUD，也要先找现有表，再按需登录 Eta 建表并持久记录 code，供后续功能复用。
---

# 从业务需求到可复用的 Eta 数据表

[巡检建表步骤](references/readme.md) · [管理和数据接口](references/api.md) · [字段约束](references/entity.md) · [前端示例](references/examples.md) · [Go 集成](references/development.md)

## 前后端分离与静态部署

当项目要求静态前端时，浏览器直接调用 Eta 或经过 Nginx 同域代理。建表脚本属于开发工具，不需要在部署环境引入 Node 服务。若项目没有已有的配置约定，在入口和登录页先加载同目录的 `./config.js`，读取 `window.APP_CONFIG`（新项目按业务命名）。缺少配置时 baseurl 默认 location.origin，basepath 默认 /。API 前缀独立于页面挂载路径，静态资源和登录跳转使用相对路径。测试根路径、任意子路径、代理前缀和会话失效。

公开示例只提交 config.example.js 和脱敏模型。忽略部署配置、.env*、.eta/ 和本地日志。浏览器和静态资源不能包含开发凭据。默认使用 private，业务账号需要模板 Read。仅在明确要求公开填写时才设置 type 为 public。匿名填写仅向 ready 公开模板 POST /data/{code}/create，带 X-App-Id，默认一次一条，核对 rows_affected。不能匿名查询定义或答案。其余访问需要用户本人登录。所有数据访问权限由 Eta 服务端执行。

## 先判断存储需求

用户说“做个工单页”“收藏下次还能看”“给首页加未处理工单数”就开始判断。区分短暂 UI 状态、现有模块已有的数据、需要新表的业务对象。临时筛选状态不建表，部门或用户等优先使用原生接口。列表、编辑、详情、统计和导出通常共用同一张业务表。不要为每个页面各建一张表。

1. 在**前端项目根目录**读取 `.eta/tables/*.json`。按 key、purpose、title、字段含义检索，查找已有请求层中的 /data/ 路径和业务类型。不要依赖聊天记忆。已匹配时沿用 definition.code，即使本次用户换了叫法。
2. 对已授权的实际接入任务，主动执行下文的远端检查和初始化。用户只要求代码、演示、离线开发时仅生成代码与计划，不调用写接口，也不把待建表登记为已建表。若用户只要既有表的前端代码，可直接复用记录，无需索取管理凭据。
3. 无法确定两个模型是否同一业务对象时，先比较字段和数据归属。仍有歧义再请用户选择。已登记的表不可见时不能换个 code 绕过冲突。

## 连接 Eta

先核对目标环境和用户允许的操作。使用用户提供的 Eta API 根地址、登录账号和密码。检查环境变量是否存在即可，不打印值。缺少信息时一次问齐，示例问法如下。

> 这个功能需要在 Eta 保存工单。我会先查已有表，缺失时在指定应用创建。请提供 Eta API 根地址、目标应用和可管理模板的账号，并将密码通过本机密钥输入或环境变量 ETA_PASSWORD 提供。请勿在聊天里粘贴密码。若只授权查表，请注明。

已有可用且获授权的客户端登录方式时复用它。不要向浏览器代码、命令行参数、日志、模板计划或表记录写入账号密码、令牌。访问地址只使用用户确认的目标。遇到无权限或登录失败时停止远程操作，保留开发进度并明确缺失条件。

## 接入约定

- 复用项目已有请求层。缺少时参考 [Fetch 实现](references/client.md)。示例中的 api(path, body) 用 POST 发送 JSON，Authorization 原样传入登录结果 authorization。检查 HTTP 状态和 success，返回解包一次的 result。
- 先确认目标服务、应用和测试环境。普通用户页面只需业务表权限。建表需有模板管理权限的操作员，例如通过独立初始化命令或管理页执行。不要把管理员凭据放进浏览器构建产物。
- 组件只调用数据层。使用项目现有表单、缓存和分页方案；未连接真实服务时用模拟请求验证并说明尚未联调。

## 1. 先查表，再将需求映射成结构

每个独立业务对象定义一个模板。先核对现有模板编码和字段，选用稳定的英文小写下划线编码。按业务选择 namespace，不依赖它隔离重名 code。用关联 ID 表达关系，显示标签与存储值分开。默认物理表为 d_ 加 code，API 使用裸 code。先精确匹配 code，没有时才按实际表名回退。device 与 d_device 是独立编码。原样保留前导 d 和下划线，禁止自动截短、补前缀或改建替代表。发现目标为旧版或尚未确认修复时，先确认前导 d 或下划线的编码能按原值解析，再进行数据读写。

```js
const definition = {
  namespace: "workshop", code: "repair_order", title: "维修工单", status: "ready",
  table: { fields: [
    { name: "subject", type: "string", title: "标题", comment: "工单标题", binding_tag: "required" },
    { name: "stage", type: "string", title: "状态", comment: "open 或 closed" },
    { name: "priority", type: "integer", title: "优先级", comment: "数字越大越紧急" }
  ] }
}
```

字段需要 name、type、title、comment。短文本 string，长文本 text，开关 bool，整数 integer，数值 numeric，结构化内容 json，多选 array_string。时间、文件和空间类型先核对部署支持与序列化格式。不要重复定义公共字段 id、updated_at、creator_id 等。使用可信的代码定义表结构，不把用户自由输入透传为表名、字段标签或索引。

## 2. 查重并初始化

在前端项目根目录执行随附的 [Node 脚本](scripts/provision.mjs)。以下命令中的 SKILL 指向本技能实际安装目录，例如 .agents/skills/eta-template 或 .claude/skills/eta-template。需要 Node.js 20+。使用 ETA_API_URL、ETA_USERNAME、ETA_PASSWORD 和可选的 ETA_APP_ID。脚本通过 /oauth2/login 登录，凭据仅在本次进程使用。

```sh
# 第一次查看当前应用和模板，通配符要加引号。超过 50 项时继续翻页
node "$SKILL/scripts/provision.mjs" discover '*' 1
# 检查候选模板字段
node "$SKILL/scripts/provision.mjs" describe repair_order
# 已登记的表只做核验
node "$SKILL/scripts/provision.mjs" verify repairs
```

- **已有本地登记**。verify 使用业务键，按已记录的 code 核验远端与读取权限。后续业务请求直接使用 /data/{definition.code}/query 等路径。
- **远端有表，本地未登记**。按远端真实字段生成计划，运行 adopt。即使表名与最初设想不同也复用原 code。adopt 不创建远端表。
- **确实缺表**。确认当前应用、账号的可见范围和建表授权。AI 自行选择稳定 code，并生成 JSON 计划，用户无需设计字段或手工建表。将上面的 definition 转成纯 JSON，放入如下结构。该例只演示一个字段。

```json
{
  "key": "repairs",
  "purpose": "维修工单，供工单列表、详情、首页统计共用",
  "definition": {
    "namespace": "workshop", "code": "repair_order", "title": "维修工单", "status": "ready",
    "table": {"fields": [
      {"name": "subject", "title": "标题", "type": "string", "comment": "工单标题", "binding_tag": "required"}
    ]}
  }
}
```

```sh
# 两种模式选其一。计划文件由 AI 生成，位于项目前端根目录
node "$SKILL/scripts/provision.mjs" adopt repair.plan.json
# 建表模式必须提前设置 ETA_APP_ID 为已核实的应用 ID
node "$SKILL/scripts/provision.mjs" apply repair.plan.json
```

apply 先 POST /template/query 精确查询 code，仅在未登记且明确返回空数组时 POST /template/create，body 为 { data: [definition] }。随后回查模板并登记，最后用 /data/:code/query 验证。创建超时或结果未知时先 describe 核对，禁止盲目重发。读取失败时保留已确认模板记录，报告业务表尚未验证。字段冲突、禁用状态、应用不符或已有表消失时停止写入，列出差异。

## 项目长期记忆

- 脚本在项目内创建 `.eta/tables/<key>.json`。key 是业务对象，definition.code 是服务端真实模板编码，template_id 是模板记录 ID，target 是 API 地址和应用 ID 的指纹。不同会话、不同 AI 工具共用这份目录，升级技能不影响记录。跨会话在本机保留。公开仓库只共享脱敏定义，忽略真实环境登记。不要把密码、令牌或真实业务数据放进去。
- 新需求先搜文件再核对远端。例：已有 repairs → repair_order，用户让首页显示未处理数量时，调用 /data/repair_order/count，按 stage = open 过滤。字段不存在时先核对模型，不能新建同义表。
- 若部署启用了专用加密、使用自定义物理表名或非标准编码，改用项目客户端完成等价查询。使用真实 code、namespace、字段和用途记录映射，明确标注手动管理，避免让通用脚本改写。不要为适配示例重建已有表。
- 代码中将 code 集中为业务常量。按需复制 [数据客户端](assets/eta-table.mjs) 到前端项目。页面渲染只用 tableClient，脚本和建表凭据不进入前端构建。

需防止并发重复写入时，可在 definition.table 指定 `"indexes":[{"class":"UNIQUE","fields":["room_id","day","slot"]}]`。字段必须来自该模板。脚本校验索引声明，数据库实际唯一性需另做并发验证。普通时间区间仅约束起点不能防重叠，应转换成固定粒度的占用记录并批量写入。

## 3. 生成 CRUD 页面

以下片段对应不同 UI 事件，禁止将其串成页面启动脚本。

```js
import { tableClient } from "./eta-table.mjs"
const orders = tableClient(api, definition)
const page = await orders.list({
  filters: [{ column: "stage", operator: "=", value: "open" }],
  order_by: [{ column: "priority", asc: false }], page_num: 1, page_size: 20
})
const rows = page.data ?? []
const total = page.total ?? 0
```

- 新建时调用 orders.add({ subject: "更换滤网", stage: "open", priority: 2 })。创建响应可能只有 rows_affected，保存成功后重新查询。
- 详情使用 orders.detail(row.id)，对应 POST /data/repair_order/detail/:id。ID 始终保留字符串。
- 编辑调用 orders.edit(row, { stage: "closed" })。row 来自最新查询，保留 updated_at 毫秒数。后端要求完整字段时合并已加载的业务字段。发生冲突重新读取并保留用户草稿。
- 删除前让用户确认具体记录，调用 orders.remove(row)。单条写入也使用 data 数组。删除当前页最后一条后回退到有效页。
- 分页、筛选、校验、加载、空列表、保存失败和重复提交都应处理。禁用按钮只改善交互，后端权限仍需配置。

## 4. 验收

验证初始化第二次调用不会重复建表，冲突时不会覆盖旧定义。用模拟数据或已获准的独立测试表检查创建、查询、详情、更新、刷新后的版本与删除。仅删除本次明确允许清理的测试数据。核对网络请求没有把系统字段、UI 状态或登录信息写入业务列。报告业务键、记录文件路径、新建或复用结果、模板编码、字段、目标应用、执行过的操作及未验证部分。

## 模板维护与删除边界

- 普通页面删除工单使用 /data/repair_order/delete。/template/delete 操作的是整张表的模板，当前回调会重命名物理表，还可能处理历史表。清理联调记录时绝不能调用它。
- 只有任务明确要求修改结构时才考虑 /template/update。先读取完整定义、id 与 updated_at，比较字段和索引，保留未修改配置。现有 code 和物理表名不能改名。回调会处理列、索引和触发器，先输出变更范围、数据兼容方案以及恢复方式。
- 对多个业务表分别查重。例如维修工单引用设备时，先查设备表定义，再在工单里保存字符串 device_id。表格一次查完当前页的设备名称，避免为每行重复请求。不要假设模板会自动生成外键或级联删除逻辑。
