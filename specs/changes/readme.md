# 独立需求与并行开发

[项目路线图](../plan.md) · [模块长期规格](../readme.md) · [内部 Skill](../../.agents/skills/eta-change-management/SKILL.md) · [本地工具](../../.agents/skills/eta-change-management/scripts/change.py)

一个可独立交付的需求占一个目录，允许跨模块，也允许多人同时开发同一模块的不同需求。每个需求有自己的分支、状态、负责人、验收记录和接续点。简单的文字修正可省略登记。

## 创建需求

1. 在目标仓库确认 GitHub Issue 和负责人。先查看现有记录，避免重复登记。优先使用已关联的 Issue 编号，无 Issue 时用本地日期、短名称和六位随机十六进制后缀生成编号，降低不同工作树的重名概率。已有本地需求后来获得 Issue 时只补上关联，保留原目录名。
2. 从仓库根目录运行下面的命令。工具只使用 Python 标准库，不访问 GitHub，不切换分支，不自动提交。示例会写入新需求，按实际情况选择一条创建命令。

```sh
eta_change() {
  uv run --no-project --python "$(pyenv which python)" --no-python-downloads \
    .agents/skills/eta-change-management/scripts/change.py "$@"
}
eta_change list
```

| 场景 | 示例 |
| --- | --- |
| A 开发完整模块 | `eta_change create workflow --issue 123 --owner alice --modules workflow --title 工作流模块 --size large` |
| B 维护模板权限 | `eta_change create template-permission --issue 124 --owner bob --modules template,authorize --title 模板权限 --size medium` |
| A 同时修复另一个小问题 | `eta_change create upload-retry --kind fix --owner alice --modules file --title 上传重试` |

3. 有 Issue 时目录形如 `specs/changes/123-workflow/`，默认关联 `feat/123-workflow`。无 Issue 时形如 `20261222-upload-retry-8c4b21`。类型可选 feat、fix、refactor、docs、test、chore。已有专用分支时显式传 `--branch 分支全名`。请在对应需求的分支或工作树中创建并保存文件，避免无关变更混在一起。
4. 填写新目录的 readme.md。small 默认单页，medium 增加 design.md 和 tasks.md，large 再加 requirements.md。需要时拆出数据库、权限或接口专题。每个入口保留开头的编号、Issue、状态、负责人、分支字段及全角冒号，编号与目录一致。不要把令牌、密码或客户数据写进记录。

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
