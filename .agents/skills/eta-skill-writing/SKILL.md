---
name: eta-skill-writing
description: 维护仓库根 skills 下供下游项目使用的 Eta 调用技能、脚本、示例和安装器。用于下游 Skill 编写与安装验收。
---

# 编写下游 Eta Skill

目标读者是在另一项目中调用 Eta 的 AI。发布位置是 [skills/](../../../skills/readme.md)，内部维护规范留在 .agents/skills。下游安装后可能没有 Eta 仓库。

1. 从业务需求写触发描述。使用 `skills/eta-<模块>/SKILL.md`，YAML 中 name 与目录一致，description 说明何时使用及与相邻模块的分工。先看同类 [eta-template](../../../skills/eta-template/SKILL.md) 或 [eta-file](../../../skills/eta-file/SKILL.md)。
2. 给出最短成功路径、失败分支和验收方式。说明 API 基址含代理前缀、登录用户与 APP、参数、关键响应、需保存的 ID 或 code、过期与重试策略。只列已确认的接口。
3. 区分开发时建表授权与最终用户会话。真实凭据仅经获准的本机环境提供，禁止写入 Skill、静态配置、日志或登记。写操作先核实目标及范围，超时先回查。
4. 详细说明放 references，可复用代码放 assets，自动化放 scripts。由 [OpenAPI 构建](../eta-openapi/SKILL.md)同步的参考页从源文档更新。独立安装后引用必须可用，不能指向仓库外层的 doc、pkg 或内部 Skill。
5. 更新[安装说明](../../../skills/readme.md)。依赖 eta-api 时核对[安装器](../../../skills/install.py)的 consumers。内部 Skill 不加入安装器。

## 安装验收

从仓库根执行，设置 FRONTEND 为全新临时目录，替换示例技能名。安装器跳过已有目录，旧副本不能用于验证新内容。

```sh
FRONTEND="$(mktemp -d)"
uv run --no-project --python "$(pyenv which python)" --no-python-downloads skills/install.py both "$FRONTEND" eta-template
node --test skills/tests/*.test.mjs
```

分别检查临时目录中 .agents/skills 与 .claude/skills 的入口、依赖、相对链接和脚本。用目标场景演练正常请求、鉴权失败和重试。涉及建表时验证二次运行复用登记。报告模拟与真实服务的验证范围。

## 单一来源

保留独立 SKILL.md，维护触发条件、操作顺序、授权边界、失败恢复和工具用法。API 字段、返回值及业务示例在 doc 维护，构建时生成可离线读取的 references。入口使用包内相对链接，按需加载。仅下游专用内容单独维护，避免与生成文件同名。
