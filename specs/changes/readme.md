# 独立需求与并行开发

[项目路线图](../plan.md) · [模块长期规格](../readme.md) · [内部 Skill](../../.agents/skills/eta-change-management/SKILL.md) · [本地工具](../../.agents/skills/eta-change-management/scripts/change.py)

一个可独立交付的需求占一个目录，允许跨模块，也允许多人同时开发同一模块的不同需求。每个需求有自己的分支、状态、负责人、验收记录和接续点。简单的文字修正可省略登记。

## 创建需求

默认一个需求、一个编号、一个分支、一个独立工作树、同一时间一个主开发会话写入。可以在主仓库 `main` 直接开聊。咨询、评审不创建工作树。明确开始新独立需求时由 AI 选择下表中的入口，原对话核对目录后继续。已有需求直接[恢复](#恢复和交接)。

| 当前对话位置 | 新独立需求的处理 |
| --- | --- |
| 干净的主仓库 main | 执行 start，创建同级 `eta-worktrees/<完整编号>/`，主仓库不切分支 |
| 外部工具预建、干净且未关联需求的独立分支 | 在当前目录执行 adopt，保留路径和分支 |
| 其他需求占用或不符合复用条件 | 保留现场，确认新任务独立后在主仓库执行 start |

### 准备命令

以下命令适用于 macOS 和 Linux。将函数放入自己的 shell 配置或在仓库内定义。uv 使用 pyenv 当前解释器，首次使用需要安装 PyYAML 到 uv 管理的环境。脚本不会修改全局 Python。

```sh
eta_change() {
  uv run --no-project --python "$(pyenv which python)" --no-python-downloads \
    --with pyyaml==6.0.3 python .agents/skills/eta-change-management/scripts/change.py "$@"
}
git status --short --branch
git worktree list
eta_change list
```

### 在主仓库开始

先查 GitHub Issue 和现有工作树。下面三种场景按需选一种。示例会创建实际分支和目录。

```sh
eta_change start workflow --issue 123 --owner alice --title 工作流模块 --modules workflow --size large
eta_change start upload-retry --owner davy --kind fix --modules file --size small --title 上传重试
eta_change start api-notes --owner bob --kind docs --no-config
```

1. `start` 只在干净的主仓库 main 上运行。获取本仓库管理锁后执行 `git pull --ff-only origin main`，核对本地与远端跟踪提交。若主仓库还在其他分支，先确认工作已保存且无人使用，再由维护者切到 main。遇到分叉、网络故障或本地领先时停止核对。繁忙时稍后重试，不要删除锁文件。
2. 使用 `--issue 123` 时生成 `feat/123-workflow` 和 `../eta-worktrees/123-workflow/`。无 Issue 时使用本地日期、短名称和六位随机十六进制后缀。后补 Issue 时保留原编号。未传标题或模块时先用短名称，可在登记页细化。类型可选 feat、fix、refactor、docs、test、chore。指定依赖时传 `--base feat/上游编号`，先核实该本地分支提交并记录合并顺序。
3. 原会话有权限时显式指定输出目录继续，也可在该目录新开会话。核对 `pwd`、`git status -sb` 和 `eta_change current`。会话必须能写入该目录，切换 shell 路径不会改变工具的权限或上下文。只在该目录开发、测试、暂存、提交和推送。不要让其他会话同时修改它。
4. 填写独立的 `specs/changes/<编号>/readme.md`。所有规模先生成入口和 requirements.md（Small 为修复记录），后续按[阶段命令](#阶段命令)生成其余文档。保留编号、Issue、状态、负责人、分支、基线分支、基线提交字段及全角冒号。不要记录凭据。
5. 若创建过程中出错，先查 `git worktree list` 和输出目录。工具不会强制回滚已创建的工作树或分支。已有分支需要补登记时在相应工作树执行下方手动流程的登记步骤。

### 复用外部工作树

例如 Orca 已为对话准备了 `alice/question`，确认没有其他需求或会话占用后，在该工作树内运行。命令和上面的 start 二选一。

```sh
eta_change adopt upload-retry --owner alice --kind fix --modules file --size small --title 上传重试
eta_change current
```

adopt 在共享管理锁内同步同一克隆的主仓库 main，核对当前分支、基线、Issue 和已有登记。HEAD 必须等于同步后的 main 或指定的本地 --base。分支和目录无需包含需求编号。默认按下节分配独立配置，--no-config 跳过生成。两种模式都拒绝已有本地配置或配置链接。工作树管理字段记录为“外部”，start 记录为“Eta”，create 记录为“手动”。

遇到未提交修改、已有提交、基线不符或配置冲突，保留现场，禁止自动重置、搬迁或覆盖。若已登记，回到对应目录核对 current。归属不明时先核对用户目标。管理锁忙时稍后重试，网络或基线故障先解决同步问题。中途失败时检查配置、需求目录和工作树列表，确认是否已部分写入，避免重复 start 或 adopt。

### 测试环境

复用主仓库已有的 PostgreSQL 和 Redis 服务。默认从主仓库 `.local/config_local.yml` 读取本机连接参数，在新工作树独立生成同名文件，权限为 0600。仅选取数据库、Redis、登录校验及少量运行参数。不复制整个 .local、.env、第三方配置和 Docker 数据。配置包含本地服务凭据，只在可信工作树使用，不要强制加入 Git。

| 资源 | 分配规则 |
| --- | --- |
| PostgreSQL | 按完整编号生成 schema 和 APP schema 前缀。首次集成测试可执行迁移 |
| Redis | 预留 DB 3–15，按顺序跳过主仓库和本地其他工作树配置中的 DB。可传 `--redis-range 8-12`。耗尽时停止 |
| HTTP、监控、节点号 | 从 8081、6061、1 开始，跳过已登记配置使用的值 |
| 纯文档需求 | `--no-config` 不需要本地服务配置，不执行依赖 http_tes 的测试 |

分配依据是本次克隆的工作树配置，不探测外部进程、其他克隆、其他用户或 Redis 中的历史数据。请预留服务实际支持的 DB，多个克隆使用不重叠的范围。复用前核对遗留缓存与环境变量覆盖，启动前检查系统端口。禁止清空共享服务。各工作树仍可能影响共同的数据库级迁移和外部资源，需协调执行。

### 合并后清理

外部工作树由创建方清理。即使目录恰好位于 Eta 管理目录且名称等于编号，finish 也会拒绝带有外部标记的工作树。旧记录沿用原有检查。

对 Eta 创建的工作树，关闭目标会话和服务，确认工作已提交推送、PR 已合并，再在主仓库使用完整编号执行。示例仅针对上面的 #123。

```sh
eta_change finish 123-workflow
git worktree list
```

`finish` 同步主仓库并核实目标分支、需求记录和提交祖先关系。含未提交、未跟踪、其他忽略文件或被修改的生成配置时拒绝清理。备份并移走需保留的文件后再尝试。Squash 或 rebase 合并可能无法通过祖先检查，需人工核实，工具不会强制删除。清理只移除工作树及其中未修改的生成配置，保留本地分支、远端分支、数据库和 Redis 数据。需求状态与归档按[完成和归档](#完成和归档)处理。

### 手动登记与兼容

只读的 `list`、`current` 和只写记录的 `create` 仍可单独用标准库运行。需要人工安排工作树时，先同步基线再预览分支名，以下示例不生成本地配置。

```sh
register_workflow_change() {
  eta_change create workflow --issue 123 --owner alice --modules workflow \
    --title 工作流模块 --size large "$@"
}
git pull --ff-only origin main &&
branch=$(register_workflow_change --preview) &&
git worktree add -b "$branch" ../eta-worktrees/123-workflow main &&
cd ../eta-worktrees/123-workflow &&
register_workflow_change --branch "$branch" --check-base &&
eta_change current
```

`--check-base` 只核对本地起点、分支和工作区。补登记已有开发提交的分支时，省略该选项并核实共同祖先是否仍为原始起点。无 Issue 时登记必须传回预览得到的同一分支名。

## 阶段命令

在需求工作树中运行 `eta_change current`，核对入口和当前状态。每次只执行当前满足条件的一步。按[分级规则](../../.agents/skills/eta-workflow/SKILL.md#按当前阶段推进)选择 start、adopt 或 create 的 `--size small|medium|large`，默认 large。Quick 可免登记。仅入口含 `流程版本：2` 时使用分级路径。

- Small 填写 requirements.md 后运行 `eta_change phase developing`，随后从下表的测试步骤继续。
- Medium 填写 requirements.md 后运行 `eta_change phase planning`，不传确认。编写计划后从下表的 plan_review 开始，同时展示需求与计划，联合确认后进入 designing。
- Large 和旧版有规模的记录按下表依次执行。确认摘要必须来自本次明确回复。没有规模的历史记录沿用手工流程。

| 时机 | 操作 | 结果 |
| --- | --- | --- |
| 已调研现状，与用户讨论并写好 PRD | `eta_change phase requirements_review` | 展示 PRD，等待用户确认 |
| 用户已确认需求 | `eta_change phase planning --confirmed "用户确认首版范围和验收标准"` | 记录确认并生成 plan.md |
| 已列出各阶段任务与交付清单 | `eta_change phase plan_review` | 展示计划，等待用户确认 |
| 用户已确认计划 | `eta_change phase designing --confirmed "用户确认实施步骤和交付物"` | 记录确认，在 doc/modules 下设计 |
| 设计完成 | `eta_change phase developing` | 实施并编写测试 |
| 开发完成 | `eta_change phase testing` | 执行测试和回归，记录实测结果 |
| 通过验证 | `eta_change phase documenting` | 按影响更新 doc、OpenAPI、skills 和索引 |
| 交付物与验收证据齐备 | `eta_change phase review` | 汇报结果，等待评审或合并 |

`phase` 只操作当前分支唯一匹配的记录。它检查顺序、未填写的模板和确认摘要。新版在送审时保存正文摘要，确认及后续推进时复核。只忽略任务勾选、工具生成的确认行、独立的 `## 进度与证据` 二级章节及首尾空白。该章节仅记录执行情况，范围、任务和验收条件必须留在正文。实质变化先退回，保留确认历史。用户授权和内容质量需要人工或会话核实。切换后同步入口的当前进度、下一步和阻塞条件。不要把命令示例当成已获得的确认。

| 文件 | 生成时机与用途 |
| --- | --- |
| readme.md | 登记时生成，保存编号、分支、基线、规模、导航和接续点 |
| requirements.md | 登记时生成草稿。按 FR-001 等编号列出场景、规则、边界与验收条件 |
| plan.md | 进入 planning 时生成。T001 等任务对应 FR，记录进度、依赖、验证与交付，不再另建 tasks.md |
| testing.md | large 进入测试时生成。其他规模按需选择，也可直接记录在计划里 |

进入 designing、developing、testing 时可指定 `--topic testing`，保留已有测试内容。设计阶段按[文档规范](../../.agents/skills/eta-doc-writing/SKILL.md)在当前工作树 doc/modules/<包路径>/ 直接维护设计、建模及接口，入口手工链接受影响模块。Small 在修复记录中说明方案及验证。保留历史专题与原链接。

需求被退回或范围变化时执行 `eta_change phase draft`，按规模重新送审。升级使用 `eta_change phase draft --size large`（Small 也可升至 medium），不手改规模或流程版本。仅计划退回或重大调整时执行 `eta_change phase planning`，修订后再次提交计划确认。退回保留旧文件和确认历史，注明失效内容。验证发现缺陷可回 developing 修复。

## 巡检

在主仓库 main 执行 `eta_change doctor`。它读取本地 main 工作区与 Git 登记工作树，按编号展示未结束、满 14 天未更新、合并待验收、完成待清理、基线依赖和任务勾选异常。分支头等于原始基线不算合并。仅凭主线有同名记录无法确认 squash 或 rebase 合并，需维护者核实。依赖提示只检查非 main 基线分支，其他依赖查接续点。记录冲突时逐项核对，不能直接据此修改或清理。命令不拉取远端、不修改状态。

## 恢复和交接

- 用户明确指定的需求优先，其次是当前会话的任务，再用 `eta_change current` 按当前 Git 工作树的完整分支名精确匹配。只在唯一匹配时输出入口路径。不以负责人、文件更新时间、分支片段或总计划决定当前任务。
- 每个分支同时关联一个未结束需求。多个开发者可协同一个需求，由负责人更新接续点。一个人并行多个需求时使用不同分支，若要同时运行多个 AI，建议分别使用独立 Git worktree 或独立克隆。
- `eta_change list` 只汇总当前工作树可见的记录，包含未移入归档的终态记录。没有共享到当前工作树的其他分支记录不会出现。跨开发者协调以共享 Issue、PR 或已合并的记录为准，分支间不存在全局锁。
- 若工作区和指定任务不符、没有唯一匹配或 HEAD 已分离，核对身份和目标后再继续。分支改名时同步修改需求入口。完成一个步骤后写明本需求的日期、已完成内容、验证结果、下一步、阻塞和恢复条件。

## 状态与协作

新版入口手工维护下列独立字段，保留全角冒号，变更时同步更新日期和接续点。保留状态字段表示阶段或终态。下表 blocked 和 paused 作为状态仅适用于旧版。

| 字段 | 取值与操作 |
| --- | --- |
| 执行 | active 正常，partial 仅继续无依赖工作，blocked 或 paused 停止推进。写明原因、下一步、恢复条件，满足条件后改回 active，阶段不变 |
| 验收 | pending、failed、passed。验收依据填写测试记录和验收结论 |
| 合并 | pending、merged。合并依据填写维护者核实的 PR 或主线提交 |
| 需求版本、计划版本 | phase 维护的送审摘要，禁止手改 |


| 状态 | 含义 |
| --- | --- |
| draft | 正在讨论需求，尚有范围或方案待确认 |
| requirements_review | 等待用户确认 PRD |
| planning | 需求已确认，编写实施计划 |
| plan_review | 等待用户确认实施计划 |
| designing | 计划已确认，按需设计 |
| developing | 开发并编写测试 |
| testing | 执行测试、验证和回归 |
| documenting | 验证后更新正式资料 |
| review | 等待评审或合并 |
| blocked | 记录阻塞原因和恢复条件，继续不受影响的工作 |
| paused | 暂停，保留接续点，明确恢复后再推进 |
| done | 验收完成且已核实合并 |
| cancelled | 已确认取消，保留原因和遗留影响 |

日常推进使用 phase。暂停、阻塞、恢复及终态手工记录，暂停时写明原阶段，恢复时回到该阶段。旧记录含 ready 或 tasks.md 时继续沿用原流程，不强制迁移。接续工具能定位草案、评审、暂停或阻塞中的需求，但定位不授予实施、合并或发布权限。

若两个需求都修改通用服务、注册器、同一迁移或 OpenAPI 生成源，在各自入口记录依赖和影响，约定合并顺序。整合最新基线后重新生成产物并回归双方场景。多工作树共享 PostgreSQL、Redis 时隔离测试数据和缓存，涉及相同迁移时协调串行执行。单个进程的 go test -p 1 无法协调另一位开发者的进程。

## 完成和归档

1. 将确认过的长期规则同步到对应模块规格。按需更新正式文档、契约和下游 Skill。记录测试证据、未验证范围和 PR。只在项目级阶段、里程碑或跨需求依赖变化时更新路线图。
2. 维护者在需求入口记录验收与合并依据，两者齐备才标 done。原分支已合并时通过单独的维护分支将收尾记录送回主线，不直接修改 main。取消经确认标 cancelled。清理和归档分别取得授权。测试通过不等于已经合并。需要归档时，将整个目录移到 `specs/changes/archive/<年份>/<编号>/`，保留原编号和历史，不覆盖已有目录。
3. 移动后修正相对链接和外部引用，检查历史记录仍可读。归档目录不参与 current 和 list，创建时仍检查已归档的 Issue。
