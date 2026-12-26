# 自定义SQL查询

- 编号：20261225-custom-sql-3e355f
- Issue：无
- 类型：feat
- 状态：documenting
- 负责人：davy
- 分支：feat/20261225-custom-sql-3e355f
- 基线分支：main
- 基线提交：c5a4560acd1c4181f53555e65dcfe238eabf1a17
- 模块：template,authorize,custom-sql
- 更新日期：2026-12-26
- 规模：large

## 需求概述

在当前 APP 内以即时查询和预定义查询支持只读多表报表，提供工作台、AI Skill 和结果导出。

## 文档导航

- [需求](requirements.md) · [计划](plan.md) · [测试](testing.md)
- [模块](../../../doc/modules/customsql/readme.md) · [设计](../../../doc/modules/customsql/design.md) · [数据库](../../../doc/modules/customsql/database.md) · [接口](../../../doc/modules/customsql/api.md)

## 当前接续点

已按 Eta 框架重做实体、迁移、路由和响应，补全字段级与操作级规格。已迁移正式文档至 doc/modules/customsql，调整协作规范和 Skill 生成。接口参考已按 File 的 A–J 结构重写并同步。下一步按 T014 联调正式 Template 授权，再完成跨身份、撤权及跨端验收。
