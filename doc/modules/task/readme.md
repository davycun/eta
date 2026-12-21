# 任务记录与导入导出边界

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

DataTask 描述任务名称、目标表、状态、处理进度和失败信息。当前默认 Controller 的 Import、Export 方法为空，默认 Service 也没有实际导入导出逻辑。业务方需实现任务生产和执行流程。

## 展示已有任务的进度（前端本地）

`POST /task/query`

这是针对已有记录的展示函数。task 实体配置限制了方法，当前路由注册器的限制分支将多个处理器映射到 Create。接入前先由后端确认查询路由，避免直接请求。

```js
function progress(task) {
  if (!task.total) return "等待总数"
  return Math.round(100 * (task.processed_count ?? 0) / task.total) + "%"
}
```

## 展示失败信息（前端本地）

`POST /task/detail/:id`

字段来自 DataTask，示例仅消费已取得的对象。失败文件可交给[文件模块](../storage/readme.md)处理，具体下载路径由任务实现提供。

```js
const summary = {
  failed: task.fail_count ?? 0,
  reason: task.fail_reason,
  file: task.fail_file_path
}
```

## 联调要点

上面的路径是期望的接入位置，当前不能依赖这些接口完成任务闭环。上线前需要验证任务创建、状态变化、失败记录和结果文件。

## 源码入口

[task/entity.go](../../../pkg/module/task/entity.go) · [controller/controller.go](../../../pkg/core/controller/controller.go) · [service/service_import.go](../../../pkg/core/service/service_import.go) · [service/service_export.go](../../../pkg/core/service/service_export.go) · [controller/registry.go](../../../pkg/core/controller/registry.go)
