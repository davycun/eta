# Template 模板管理权限

- 编号：20261222-template-permission-cd09b0
- Issue：无
- 类型：feat
- 状态：review
- 负责人：davy
- 分支：feat/20261222-template-permission-cd09b0
- 模块：template,authorize,integration
- 更新日期：2026-12-22

## 范围与协作

维护者确认保留现有模板管理和读取策略。本次只补充[模块文档](../../../doc/modules/template/readme.md)及 HTTP 集成测试，验证普通成员创建和查询模板的现有行为。不调整权限、接口或数据库结构。

- 开发基线为 origin/main 的 d061d76。负责人暂按原工作分支名 davy 登记。
- 未能从 GitHub 核实关联 Issue，使用本地编号。若已有 Issue，在头部补上关联即可。
- 影响范围包括 Template、组合事务、依赖模板元数据的前端、开发建表脚本和调用文档。涉及公共授权组件时需复核非模板实体行为。

## 需求与验收

[现有链路与决议](design.md) · [验收场景和记录](tasks.md)

## 当前接续点

- 文档和三个相关用例已验证，待评审。合并后再更新状态。
