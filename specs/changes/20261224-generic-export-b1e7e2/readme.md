# 通用导出服务

- 编号：20261224-generic-export-b1e7e2
- Issue：无
- 类型：feat
- 状态：review
- 负责人：davy
- 分支：feat/20261224-generic-export-b1e7e2
- 基线分支：main
- 基线提交：a80b27dcacc974114429ea6b5164527a9cd06f67
- 模块：core
- 更新日期：2026-12-25
- 规模：small

## 需求概述

为通用查询增加按权限导出表格的能力。

## 文档导航

- [测试记录](testing.md)

- [技术设计](design.md)
- [数据建模](database.md)
- [接口设计](api.md)

- [实施计划](plan.md)

- [需求说明](requirements.md)

## 当前接续点

已明确异步并发分批、按条件导出、DataTask 进度和合并后下载。已确认空筛选与 Query 一致，优先直接调用目标实体 Query。服务、接口、测试、文档和对外 Skill 已实现。已同步至原工作树并复跑导出竞态与受影响包回归。基线失败与未覆盖范围见测试记录，待维护者评审。复杂字段已由 [Issue #100](https://github.com/davycun/eta/issues/100) 单独跟踪。
