# Dictionary · 标准实体样板

[指南](../../readme.md) · [业务流程及专用接口](examples.md) · [字段](entity.md) · [公共契约](../../api/readme.md)

注册名 eta_dict，表 t_dictionary，前缀 /dict。下表每个后缀都用 POST，点击查看请求和响应。十项操作已用 [Go 集成测试](../../../pkg/module/dict/api_contract_test.go) 验证，另支持[导入](../../api/import.md)和[导出](../../api/export.md)。

| 用途 | 操作 |
| --- | --- |
| 新增和修改 | [create](../../api/create.md) · [update](../../api/update.md) · [update_by_filters](../../api/update-by-filters.md) |
| 删除 | [delete](../../api/delete.md) · [delete_by_filters](../../api/delete-by-filters.md) |
| 读取 | [query](../../api/query.md) · [detail/:id](../../api/detail.md) · [count](../../api/count.md) |
| 统计 | [aggregate](../../api/aggregate.md) · [partition](../../api/partition.md) |

选项列表用 namespace 和 category 限定范围，需要 code 时显式选择该列。内置数据和个人测试数据应使用不同命名空间。完整联调顺序见[示例](../../api/examples.md)。
