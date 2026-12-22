---
name: eta-change-management
description: 在 Eta 中创建、定位、交接和归档 specs/changes 独立需求。按 GitHub Issue 或本地编号登记，按 Git 分支识别当前任务，支持同一人多需求和多工作树。
---

# 管理独立需求

先看[使用说明](../../../specs/changes/readme.md)。定位和登记用 [change.py](scripts/change.py)，执行各阶段用 [eta-workflow](../eta-workflow/SKILL.md)。脚本只读本地 Git 信息，创建时只写新目录。

## 定位

用户明确指定的需求优先，然后看当前会话的未完成任务。需要恢复时在当前工作树运行以下命令。

```sh
uv run --no-project --python "$(pyenv which python)" --no-python-downloads .agents/skills/eta-change-management/scripts/change.py current
```

只读匹配目录的 readme.md，按需查任务和设计。分支与目标冲突、无匹配、匹配多项或 detached HEAD 时用 list 查看候选。核对工作区，不能唯一确定时先询问，不按姓名、修改时间或全局计划猜测。不要自行切分支。

## 创建和交接

- 先查现有需求和已知 Issue。沿用已确认的仓库 Issue 编号，缺失时用脚本本地生成。已有记录后补 Issue 时只补关联，保留路径与分支。不得擅自新建远端 Issue。
- 按[入口](assets/entry.md)和范围选择[单页](assets/small.md)、[设计](assets/design.md)、[任务](assets/tasks.md)和[需求说明](assets/requirements.md)。职责与验收内容参照 [eta-spec-writing](../eta-spec-writing/SKILL.md)。独立需求才需登记，随手修正文字可直接修改。
- 根据真实进展更新状态和当前接续点。draft 继续讨论，blocked 或 paused 保留阻塞、暂停原因和恢复条件。review 不代表合并。任务易主时更新负责人及下一步，不更换编号。
- 合并确认后标 done，取消经确认标 cancelled。归档前检查长期规格、链接和历史可追溯性。按[归档步骤](../../../specs/changes/readme.md#完成和归档)执行，禁止把测试通过当作归档授权。

## 工具验证

修改工具后从仓库根执行[临时工作树测试](scripts/test_change.py)。用例仅在临时目录内创建 Git 提交和分支。

```sh
uv run --no-project --python "$(pyenv which python)" --no-python-downloads .agents/skills/eta-change-management/scripts/test_change.py -v
```
