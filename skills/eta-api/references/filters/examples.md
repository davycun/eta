# 业务条件示例

[Filters](readme.md) · [查询](../query.md)

以下均为 query 的 JSON 请求体。字段取自假设的业务模板，先核对真实 code 和字段类型。

## 查询本月创建的合同

按业务时区计算月初与下月初。左闭右开，避免跨月重复。

```json
{"filters":[{"column":"created_at","operator":">=","value":"2026-12-01T00:00:00+08:00"},{"column":"created_at","operator":"<","value":"2027-01-01T00:00:00+08:00"}]}
```

## 查询两个部门及未分配部门的人员

```json
{"filters":[{"column":"department_id","operator":"in","value":["1001","1002"]},{"logical_operator":"or","column":"department_id","operator":"is","value":null}]}
```

## 判断会议室时段冲突

假定时间列为毫秒整数。已有开始时间早于拟定结束，且已有结束时间晚于拟定开始，才构成重叠。相邻时段可以衔接。

```json
{"filters":[{"column":"room_id","operator":"=","value":"101"},{"column":"start_ms","operator":"<","value":1700003600000},{"column":"end_ms","operator":">","value":1700000000000},{"column":"status","operator":"!=","value":"cancelled"}],"auto_count":true,"page_size":1}
```

编辑时另加 id != 当前记录。前端查询无法消除并发写入冲突，业务服务还需在提交时校验。
