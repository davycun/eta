# 并行需求工作树管理

- 编号：20261222-parallel-worktrees-3077da
- Issue：无
- 类型：chore
- 状态：review
- 负责人：davy
- 分支：chore/20261222-parallel-worktrees-3077da
- 基线分支：main
- 基线提交：6b6f3672f9c1d78dc4796fda5741b110b511a1bd
- 模块：workflow
- 更新日期：2026-12-22

## 需求与验收

主仓库保持 main，每个需求单独分支、工作树和会话。共用现有本地 PostgreSQL 和 Redis，维护者确认默认预留 DB 3–15。工具只处理本次克隆，不自动提交、推送、合并或删除服务数据。无其他需求依赖。

- [x] start 串行同步主仓库并创建工作树、登记和独立配置。保留原 create、list、current。
- [x] finish 核对提交祖先关系、分支、需求和工作树文件，保留分支及本地修改。
- [x] 同步[开发指南](../readme.md)、AGENTS 及内部 Skill。

## 当前接续点

已按[工具验证](../../../.agents/skills/eta-change-management/SKILL.md#工具验证)运行临时 Git 仓库测试，11 项通过。另在临时仓库按指南使用 eta_change start 创建无配置工作树，current 定位正确。本需求在工具完成前手动创建独立工作树，随后调用相同的配置生成函数。在本地独立配置下执行 `go test ./pkg/common/http_tes -run '^TestHealthDependencies$' -count=1` 通过。真实仓库未执行移除操作，未验证不同克隆的外部资源占用。等待评审及合并。
