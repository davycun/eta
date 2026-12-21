# 响应解读

[接口首页](readme.md) · [异常处理](error.md)

先检查 HTTP 状态，再检查 JSON。默认 ControllerResponse 使用 omitempty，零值、false、空消息、空 result 可能缺失。

| 路径 | 类型 | 含义 |
| --- | --- | --- |
| code | string | 业务状态，通常为 "200"，不一定等于 HTTP 状态 |
| success | boolean | 仅 true 表示业务成功。缺失按失败处理 |
| message | string | 简短说明，避免按消息文本分支 |
| full_message | string | 可选诊断信息，不直接显示给终端用户 |
| result | object | 通用实体操作的结果，专用接口另行定义 |
| result.total | integer | 总数，count 或请求统计时读取，零可能省略 |
| result.page_num / page_size | integer | 当前页及容量，详情和统计也可能带分页信息 |
| result.data | array 或 object | 详情也返回数组。默认 update 为含成功项和失败项的对象 |
| result.rows_affected | integer | 影响行数，可能省略。不能代表业务目标必然达成 |

页面展示用 data ?? []。只有请求过总数时才用 total ?? 0。不要在没有确认结果形状时统一取 data[0]。
