---
name: eta-task
description: 在前端项目中实现数据任务进度、导入导出界面与能力检查。用于对接 Eta 后端的 /task/query、/task/detail/:id。
---

# 任务记录与导入导出边界

先确认部署是否实现处理器。默认实现不完整时只提供适配层与模拟数据，明确不可直接依赖的接口。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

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

字段来自 DataTask，示例仅消费已取得的对象。失败文件可交给文件模块处理，具体下载路径由任务实现提供。

```js
const summary = {
  failed: task.fail_count ?? 0,
  reason: task.fail_reason,
  file: task.fail_file_path
}
```

## 联调要点

上面的路径是期望的接入位置，当前不能依赖这些接口完成任务闭环。上线前需要验证任务创建、状态变化、失败记录和结果文件。
