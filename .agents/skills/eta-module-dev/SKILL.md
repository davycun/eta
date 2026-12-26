---
name: eta-module-dev
description: 开发或修复 Eta Go 框架模块，处理实体、数据库迁移、通用 CRUD、专用路由、Service、Hook、授权与配置。
---

# 开发 Eta 模块

从同类模块、当前测试及已确认规格确定最小改动。先明确记录属于哪个 APP、谁能执行操作、哪些接口和下游调用必须兼容。

| 改动 | 按需读取 |
| --- | --- |
| 表、关系及实体注册 | [实体约定](references/entity.md) |
| 索引、约束、方言或数据升级 | [迁移](references/migration.md) |
| 通用或专用 HTTP 入口 | [控制器与路由](references/controller.md) |
| 替换业务流程、事务、外部副作用 | [服务](references/service.md) |
| 在默认操作前后插入校验或联动 | [Hook](references/hook.md) |
| 登录、数据范围、缓存、配置、附件签发 | [权限与配置](references/authorization.md) |

并行开发时先核对[本需求影响范围](../../../specs/changes/readme.md#状态与协作)。涉及公共注册、服务、迁移或生成源时标出与其他需求的依赖，避免顺手修改无关模块。

保持普通实体的 BaseEntity、EntityConfig 和既有 CRUD 约定。内部表单独决定是否迁移和发布。不要仅因某模块需要特例就改变全局默认行为。

同步使用[测试规范](../eta-testing/SKILL.md)。涉及公共能力时选静态实体和动态表分别回归。公开接口变化另查[契约兼容](../eta-openapi/references/compatibility.md)，更新对应文档和调用方。

## 模块合规清单

开发前在计划中指出同类模块及可复用入口。交付前逐项给出源码或测试依据，不适用项说明原因。

- [ ] 确认包路径、APP、授权资源和同类实现。普通实体嵌入 BaseEntity，定义表名常量、TableName 和 EntityConfig。
- [ ] 明确 Located、Order、Migrate、DisableApi，接入统一迁移和初始化，验证重复迁移与真实启动。
- [ ] 优先评估通用 CRUD 和 Hook。专用接口说明必要性，复用控制器响应、权限、事务及缓存机制，核对通用入口不会绕过限制。
- [ ] 运行登录、拒绝、跨 APP 和成功测试，核对下游调用、模块文档及契约。架构或公共机制例外须先取得维护者确认。
