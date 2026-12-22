# 独立需求与并行开发

[项目路线图](../plan.md) · [模块长期规格](../readme.md) · [内部 Skill](../../.agents/skills/eta-change-management/SKILL.md) · [本地工具](../../.agents/skills/eta-change-management/scripts/change.py)

一个可独立交付的需求占一个目录，允许跨模块，也允许多人同时开发同一模块的不同需求。每个需求有自己的分支、状态、负责人、验收记录和接续点。简单的文字修正可省略登记。

## 创建需求

默认一个需求、一个编号、一个分支、一个独立工作树、一个 AI 会话。主仓库 `eta/` 保持在 `main`，开发文件放在同级的 `eta-worktrees/<完整编号>/`。已有需求直接[恢复](#恢复和交接)。

### 在主仓库开始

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

先查 GitHub Issue 和现有工作树。下面三种场景按需选一种。示例会创建实际分支和目录。

```sh
eta_change start workflow --issue 123 --owner alice --title 工作流模块 --modules workflow --size large
eta_change start upload-retry --owner davy --kind fix --modules file --title 上传重试
eta_change start api-notes --owner bob --kind docs --no-config
```

1. `start` 只在干净的主仓库 main 上运行。获取本仓库管理锁后执行 `git pull --ff-only origin main`，核对本地与远端跟踪提交。若主仓库还在其他分支，先确认工作已保存且无人使用，再由维护者切到 main。遇到分叉、网络故障或本地领先时停止核对。繁忙时稍后重试，不要删除锁文件。
2. 使用 `--issue 123` 时生成 `feat/123-workflow` 和 `../eta-worktrees/123-workflow/`。无 Issue 时使用本地日期、短名称和六位随机十六进制后缀。后补 Issue 时保留原编号。未传标题或模块时先用短名称，可在登记页细化。类型可选 feat、fix、refactor、docs、test、chore。指定依赖时传 `--base feat/上游编号`，先核实该本地分支提交并记录合并顺序。
3. 在输出的目录中打开新 Codex 或 Claude Code 会话。核对 `pwd`、`git status -sb` 和 `eta_change current`。会话必须能写入该目录，切换 shell 路径不会改变工具的权限或上下文。只在该目录开发、测试、暂存、提交和推送。不要让其他会话同时修改它。
4. 填写独立的 `specs/changes/<编号>/readme.md`。small 默认单页，medium 增加 design.md 和 tasks.md，large 再加 requirements.md。保留编号、Issue、状态、负责人、分支、基线分支、基线提交字段及全角冒号。不要记录凭据。
5. 若创建过程中出错，先查 `git worktree list` 和输出目录。工具不会强制回滚已创建的工作树或分支。已有分支需要补登记时在相应工作树执行下方手动流程的登记步骤。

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

关闭目标会话和服务，确认工作已提交推送、PR 已合并，再在主仓库使用完整编号执行。示例仅针对上面的 #123。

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

## 恢复和交接

- 用户明确指定的需求优先，其次是当前会话的任务，再用 `eta_change current` 按当前 Git 工作树的完整分支名精确匹配。只在唯一匹配时输出入口路径。不以负责人、文件更新时间、分支片段或总计划决定当前任务。
- 每个分支同时关联一个未结束需求。多个开发者可协同一个需求，由负责人更新接续点。一个人并行多个需求时使用不同分支，若要同时运行多个 AI，建议分别使用独立 Git worktree 或独立克隆。
- `eta_change list` 只汇总当前工作树可见的记录，包含未移入归档的终态记录。没有共享到当前工作树的其他分支记录不会出现。跨开发者协调以共享 Issue、PR 或已合并的记录为准，分支间不存在全局锁。
- 若工作区和指定任务不符、没有唯一匹配或 HEAD 已分离，核对身份和目标后再继续。分支改名时同步修改需求入口。完成一个步骤后写明本需求的日期、已完成内容、验证结果、下一步、阻塞和恢复条件。

## 状态与协作

| 状态 | 含义 |
| --- | --- |
| draft | 正在讨论需求，尚有范围或方案待确认 |
| ready | 已明确范围和验收条件，可以实施 |
| developing | 正在实施 |
| testing | 验收和回归中 |
| review | 等待评审或合并 |
| blocked | 记录阻塞原因和恢复条件，继续不受影响的工作 |
| paused | 暂停，保留接续点，明确恢复后再推进 |
| done | 验收完成且已核实合并 |
| cancelled | 已确认取消，保留原因和遗留影响 |

状态按实际进展手工维护。评审退回可恢复 developing。接续工具能定位草案、评审、暂停或阻塞中的需求，但定位不授予实施、合并或发布权限。

若两个需求都修改通用服务、注册器、同一迁移或 OpenAPI 生成源，在各自入口记录依赖和影响，约定合并顺序。整合最新基线后重新生成产物并回归双方场景。多工作树共享 PostgreSQL、Redis 时隔离测试数据和缓存，涉及相同迁移时协调串行执行。单个进程的 go test -p 1 无法协调另一位开发者的进程。

## 完成和归档

1. 将确认过的长期规则同步到对应模块规格。按需更新正式文档、契约和下游 Skill。记录测试证据、未验证范围和 PR。只在项目级阶段、里程碑或跨需求依赖变化时更新路线图。
2. 核准合并或取消事实后设为 done 或 cancelled。测试通过不等于已经合并。需要归档时，将整个目录移到 `specs/changes/archive/<年份>/<编号>/`，保留原编号和历史，不覆盖已有目录。
3. 移动后修正相对链接和外部引用，检查历史记录仍可读。归档目录不参与 current 和 list，创建时仍检查已归档的 Issue。
