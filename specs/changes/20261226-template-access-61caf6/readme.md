# 模板与业务数据权限及匿名提交

- 编号：20261226-template-access-61caf6
- Issue：无
- 类型：feat
- 状态：review
- 负责人：davy
- 分支：feat/20261226-template-access-61caf6
- 基线分支：main
- 基线提交：8440782014a204cb5e57587c29bea7a941d6c03e
- 模块：template,authorize,integration
- 更新日期：2026-12-26
- 规模：small

## 需求概述

模板与业务数据权限及匿名提交

## 文档导航

- [实施计划](plan.md)
- [测试记录](testing.md)

- [需求说明](requirements.md)

## 当前接续点

评审调整：统一动态表路由常量，保留业务字段 Code，默认 code 和临时 name 占位符下的路由、公开提交及导出测试均通过。

FR-001 至 FR-005 已实现并完成目标回归。已更新[权限设计](../../../doc/modules/template/design.md)、[数据库](../../../doc/modules/template/database.md)、[接口](../../../doc/modules/template/api.md)、OpenAPI 及对外 Skill。待维护者评审及合并。升级前需迁移目标 APP 并补授 Read。
