# AI 开发入口

[开发指南](../readme.md) · [安装 Skill](../../skills/readme.md) · [通用 API](../api/readme.md)

| 需求 | 先读 | 执行依据 |
| --- | --- | --- |
| 连接服务 | [前端接入](../client.md) | API 根地址、登录方式、目标应用 |
| 已有标准实体 | [字段样板](../modules/dict/entity.md) | 实体前缀、操作清单、字段和权限 |
| 新业务表 | [Template](../modules/template/readme.md) | 先发现、再设计与建表，回查实际 code 并登记 |
| 操作已建表 | [动态数据](../modules/template/dynamic-api.md) | 当前 APP 对应的 code 与表结构 |
| 组合条件 | [Filters](../api/filters/readme.md) | 先查询和预览，写入以实际命中范围为准 |
| 管理目录与共享 | [Drive](../modules/drive/readme.md) | 逻辑 ID、业务授权与专用操作 |
| 直接上传附件 | [File](../modules/file/readme.md) | 业务保存 file_id，下载由业务授权 |

## 第一次交付

以[会议室预约示例](../../demo/room-booking/)为例，先确认目标应用和现有会议室、预约表。发现已有表时比较字段和约束。确需建表时只在开发阶段使用已授权的管理凭据，记录真实模板 code。前端通过当前用户登录访问，部署参数与账号分离。创建预约前检查[时间重叠](../api/filters/examples.md)，保存后重新查询并核对 ID 与版本。

验证空列表、正常读写、无权访问、版本冲突和重新登录。交付时说明哪些请求实际执行、哪些仍需后端保障。不要把设计草案、预留路由或其他 APP 的元数据当作当前部署能力。
