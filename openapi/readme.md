# Eta 接口契约工具

[自定义 SQL](../doc/modules/customsql/api.md) 的机器契约由 custom_sql.py 生成，启用或关闭 CGO 均随 Eta 初始化。

[通用 API 参考](../doc/api/readme.md) · [OpenAPI 3.0.3 JSON](openapi.json) · [运行时发现需求](../specs/api-discovery/readme.md)

当前静态文件覆盖 /dict、[/template](../doc/modules/template/api.md) 和 /data/{code} 各十项通用操作。可将 JSON 导入接口工具，按部署设置服务根地址和 Authorization。模板与动态表请求示例使用设备巡检模型，必须按当前 APP 的模板替换。另含上述三组及 /user 的 XLSX 导入和任务进度查询。另含[异步导出](../doc/api/export.md)、进度和最终文件下载。另收录 [Drive](../doc/modules/drive/api.md) 全部 15 项专用操作，来源为 [drive.py](drive.py)。[File](../doc/modules/file/api.md) 由 [file_api.py](file_api.py) 维护五个上传操作和 GET、HEAD 两个内容操作。上传使用 Authorization，代理内容使用查询参数 token。

## 对外 Skill 同步

build.py 中的 module_skills 将 customsql 映射到 eta-sql，保持 /sql 路由及安装名。以模块 Markdown 为源，同步调用参考至 references，排除 design.md 和 database.md，仓库外无法解析的源码链接保留文字。SKILL.md 和脚本独立维护。

## Python 与依赖

从仓库根目录运行。维护者使用 pyenv 选择 Python 3.11 或以上版本，uv 根据本目录的 pyproject.toml 和 uv.lock 创建隔离的 .venv。构建脚本优先使用 pyenv which python，仅在未安装 pyenv 时使用 PATH 中的 python3。禁用 uv 自动下载 Python，不修改全局解释器或仓库的 .python-version。首次运行需要获取锁定的包。

```sh
pyenv version
uv --version
./openapi/build.sh
./openapi/build.sh --check
```

只验证已有文件时运行最后一条即可。校验模式不会重写文档。修改依赖声明后显式刷新锁文件并提交差异。

```sh
uv lock --project openapi --python "$(pyenv which python)" --no-python-downloads
```

## 维护范围

- 在 [build.py](build.py) 维护共享结构、字段和操作示例。脚本生成十个操作页、通用接口首页和 openapi.json。基础规则、Filters、导入导出边界、模块用例由维护者编写。
- 每次构建同步 eta-api、eta-file、eta-drive、eta-template 的 references。修改源 Markdown 后重新构建。Skill 内的引用必须随安装包可用。
- 校验器检查 OpenAPI 规范、Markdown 的 JSON 示例语法、本地文件链接和生成内容差异。它不能证明运行服务的行为或动态模板字段正确。使用项目本地测试配置执行以下独立验证。

```sh
go test ./pkg/module/template/data -run '^TestDocumentedTemplate$' -count=1
go test ./pkg/module/dict -run '^TestDocumentedAPI$' -count=1
```

巡检测试创建并清理随机编码的动态表及模板。字典集成测试向测试 APP 写入独立命名空间的字典数据并在结束时清理。不要指向生产库。
