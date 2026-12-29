---
name: eta-change-management
description: 在 Eta 中创建、定位、交接和归档 specs/changes 独立需求。按 GitHub Issue 或本地编号登记，按 Git 分支识别当前任务，支持同一人多需求和多工作树。
---

# 管理独立需求

先看[使用说明](../../../specs/changes/readme.md)。定位和登记用 [change.py](scripts/change.py)，执行各阶段用 [eta-workflow](../eta-workflow/SKILL.md)。list 和 current 只读。主仓库用 doctor 跨工作树只读巡检。create 只登记需求。phase 更新当前需求阶段和文档。start、adopt 和 finish 共用管理锁并同步主仓库。

## 定位

用户明确指定的需求优先，然后看当前会话的未完成任务。需要恢复时在当前工作树运行以下命令。

```sh
uv run --no-project --python "$(pyenv which python)" --no-python-downloads .agents/skills/eta-change-management/scripts/change.py current
```

只读匹配目录的 readme.md，按需查任务和设计。分支与目标冲突、无匹配、匹配多项或 detached HEAD 时用 list 查看候选。核对工作区，不能唯一确定时先询问，不按姓名、修改时间或全局计划猜测。不要自行切分支。

## 新需求起点

1. 按[阶段规则](../eta-workflow/SKILL.md#按当前阶段推进)分级。核对当前任务、GitHub Issue、`git status -sb` 和 `git worktree list`。接续已有需求时在原工作树中核对 current，避免切换其他会话的分支。保留已有修改和未跟踪文件。
2. 用户可以在 main 直接开聊。咨询或评审不登记。明确是新独立需求时，由 AI 按[使用说明](../../../specs/changes/readme.md#创建需求)选择入口，无需用户预建目录或另开会话。
   - 当前在主仓库 main，执行 `eta_change start <slug> --owner <负责人> --size <规模>`。主仓库保持 main，所有开发操作指定输出目录。
   - 当前是 Orca 等工具预建、干净且空闲的独立分支，执行 `eta_change adopt <slug> --owner <负责人> --size <规模>`，保留目录和分支。先核实归属和唯一写入会话，不能仅凭目录名认领。两个命令有 Issue 时传 --issue，纯文档可用 --no-config，依赖其他需求时传 --base 并记录合并顺序。
   - 其他需求占用、脱离分支、存在本地改动或配置、起点不符时保留现场。确认是无关新需求后在干净主仓库用 start。若出现重复登记、任务归属不明、管理锁忙、同步失败或部分写入，先核对或重试，避免重复创建。未经确认不改用旧基线。
3. 告知用户目标绝对路径、分支和编号。核对 current、工作区、配置隔离和写权限后在原对话继续。权限不足时不退回主仓库修改。
4. 交付前核对本对话每个需求的工作树、分支、未跟踪文件和差异，按授权逐一核对提交、远端分支及 PR。外部工作树由创建方管理。仅对 Eta 管理的工作树，在维护者确认合并并授权清理后，停止目标会话和服务，在主仓库执行 `eta_change finish <完整编号>`。遵循[清理说明](../../../specs/changes/readme.md#合并后清理)。

## 创建和交接

- 先查现有需求和已知 Issue。沿用已确认的仓库 Issue 编号，缺失时用脚本本地生成。已有记录后补 Issue 时只补关联，保留路径与分支。不得擅自新建远端 Issue。
- 登记时生成[入口](assets/entry.md)及 requirements.md，使用[局部修复](assets/small.md)或[需求草稿](assets/requirements.md)模板。按[阶段命令](../../../specs/changes/readme.md#阶段命令)逐步生成[计划](assets/plan.md)和[测试记录](assets/testing.md)。技术设计、建模及接口按 [eta-doc-writing](../eta-doc-writing/SKILL.md) 直接写入工作树的 doc/modules，在需求入口链接。不预建空专题或另建 tasks.md。职责与验收内容参照 [eta-spec-writing](../eta-spec-writing/SKILL.md)。独立需求才需登记，随手修正文字可直接修改。
- phase 仅在已定位的独立需求工作树中运行。先阅读[阶段规则](../eta-workflow/SKILL.md#按当前阶段推进)。只有用户明确确认当前版本后才传 --confirmed，摘要记录实际决定，不凭等待时间、示例或 AI 自评代替确认。旧版记录继续原流程，不批量迁移。
- 根据真实进展更新状态和当前接续点。draft 继续讨论，blocked 或 paused 保留阻塞、暂停原因和恢复条件。review 不代表合并。任务易主时更新负责人及下一步，不更换编号。
- 验收通过并核实合并后标 done，取消经确认标 cancelled。归档前检查长期规格、链接和历史可追溯性。按[归档步骤](../../../specs/changes/readme.md#完成和归档)执行，禁止把测试通过当作归档授权。

## 工具验证

修改工具后从仓库根执行[临时工作树测试](scripts/test_change.py)。用例仅在临时目录内创建 Git 提交和分支。

```sh
uv run --no-project --python "$(pyenv which python)" --no-python-downloads --with pyyaml==6.0.3 python .agents/skills/eta-change-management/scripts/test_change.py -v
```
