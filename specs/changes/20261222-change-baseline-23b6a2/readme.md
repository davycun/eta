# 新需求分支基线与登记

- 编号：20261222-change-baseline-23b6a2
- Issue：无
- 类型：chore
- 状态：review
- 负责人：davy
- 分支：chore/20261222-change-baseline-23b6a2
- 基线分支：main
- 基线提交：d061d762357770277b46077a18d3238420d5d718
- 模块：workflow
- 更新日期：2026-12-22

## 范围与协作

新需求先同步 main，再从确认的基线创建独立分支，最后登记需求。沿用已有需求分支和旧版记录。仅调整内部流程、模板与本地工具，无生产接口变更。无已知依赖。

## 需求与验收

- [x] 在 [AGENTS](../../../AGENTS.md)、内部 Skill 和[开发说明](../readme.md)区分新建与接续，说明例外与恢复方式。
- [x] 预览分支名时不写文件。登记时复用编号，记录基线分支和提交，支持显式检查本地起点。
- [x] 使用 pyenv 和 uv 运行 `uv run --no-project --python "$(pyenv which python)" --no-python-downloads .agents/skills/eta-change-management/scripts/test_change.py -v`，7 项通过。
- [x] 在临时 Git 仓库和本地裸远端执行创建指南中的 Shell 命令，验证同步、建分支、登记与 current 定位。

## 当前接续点

本次通过 GitHub HTTPS 快进同步 main 后创建分支，SSH 连接超时。新工具实现后补登记，人工核对 HEAD、main 和 origin/main 一致。脚本检查只使用本地引用。等待评审和合并。
