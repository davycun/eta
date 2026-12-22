# 任务与验证

[需求入口](readme.md) · [现状与决议](design.md) · [HTTP 用例](../../../pkg/module/template/data/documented_test.go)

## 已完成

- [x] 验证独立分支与需求定位，梳理现有权限链路，确认保留现有策略。
- [x] 补充普通成员和未登录请求的测试，检查当前 APP schema 的物理表状态。
- [x] 同步 Template 指南、API、示例、实体说明与 Go 接入文档。

## 本地集成验证

2026-12-22 使用现有 PostgreSQL、Redis 和默认测试 APP。以下三个用例通过。

```sh
go test ./pkg/module/template/data -run '^(TestTemplateMemberAccess|TestDocumentedTemplate|TestTemplateCodeRouting)$' -count=1
```

| 用例 | 验收结果 |
| --- | --- |
| TestTemplateMemberAccess | 未登录创建返回 401，回查无定义、无物理表。临时非管理员成员创建成功，确认表存在、字段匹配，批量写入两条并查回。 |
| TestDocumentedTemplate | 初始化账号创建并查询模板，未登录模板与数据查询返回 401，动态数据十项操作通过。 |
| TestTemplateCodeRouting | 相近 code 优先按编码定位，验证物理表名回退与组合事务查询。 |

首次用裸表名检查已创建的表时未命中，改为指定 APP schema 后通过。用例使用随机编码和清理回调，删除测试表、定义、临时成员、成员关系和测试会话。

未验证自定义角色配置、跨 APP 权限、其他成员的可见范围、普通成员修改或删除模板及组合事务授权矩阵。没有生产接口或 OpenAPI 变更。
