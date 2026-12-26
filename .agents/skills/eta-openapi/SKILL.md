---
name: eta-openapi
description: 维护 Eta HTTP 接口契约、openapi 的 Python 生成器、通用操作页或同步生成的 Skill 参考。处理兼容性、构建与校验失败。
---

# 维护 OpenAPI 契约

1. 先读[构建说明](../../../openapi/readme.md)了解当前版本、依赖和生成范围。核对真实注册、请求绑定、可见性和测试响应。修改已有行为时按[兼容性清单](references/compatibility.md)检查影响。
2. 找到生成源。[build.py](../../../openapi/build.py) 定义共享 Schema、通用操作及同步范围。专用模块参考 [file_api.py](../../../openapi/file_api.py) 和 [drive.py](../../../openapi/drive.py)。不要手改生成 JSON、通用操作页或脚本管理的 references。
3. 保持版本、目录和命名。复用 $ref、公共参数、响应、认证和错误定义。分别核对路径、方法、必填、枚举、媒体类型、数组元素、嵌套、可空、字段省略和授权例外。动态业务列由目标 APP 决定。预留操作不能标为已可用。
4. Python 沿用 pyenv 选定的解释器与 uv 锁定环境，依赖变化同步 uv.lock。修改生成源或契约后在仓库根执行以下命令。只查已有产物可直接用 --check。

```sh
./openapi/build.sh
./openapi/build.sh --check
```

核对差异中的 paths、operationId、示例、生成页和对外 Skill。不要将构建成功视为服务行为验证。用对应 [HTTP 测试](../eta-testing/references/http-test.md)核对成功与失败，检查示例符合 Schema，确认序列化结果与契约一致。构建失败区分环境、源文件和生成差异，修正源头后重跑。

## 文档映射

在 build.py 显式维护模块包目录到对外 Skill 名称的映射，名称可以不同。模块指南和接口参考以 doc/modules 为源，按调用需要同步，内部设计和数据库说明默认留在仓库。变更后检查新增、遗漏和失效链接。
