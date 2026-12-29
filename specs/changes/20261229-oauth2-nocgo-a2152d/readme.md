# 修复关闭 CGO 时 OAuth2 登录包编译失败

- 编号：20261229-oauth2-nocgo-a2152d
- Issue：无
- 类型：fix
- 状态：review
- 负责人：davycun
- 分支：fix/20261229-oauth2-nocgo-a2152d
- 基线分支：main
- 基线提交：1e277f5c5cb5483e81b1fd9b490ef18d4230ed7d
- 模块：user/login/oauth2
- 更新日期：2026-12-29
- 规模：small
- 流程版本：2
- 执行：active
- 验收：pending
- 合并：pending
- 验收依据：无
- 合并依据：无
- 需求版本：无
- 计划版本：无

## 需求概述

修复关闭 CGO 时 OAuth2 登录包编译失败

## 文档导航

- [需求说明](requirements.md)

## 当前接续点

两种构建模式和 SQL 解析单测均通过，详见需求说明。无阻塞，待维护者验收。
