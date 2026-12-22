# Drive HTTP API 参考

[分步指南](readme.md) · [前端示例](examples.md) · [Go 集成](development.md) · [OpenAPI](../../../openapi/openapi.json)

BaseUrl 为 `/drive`。下表列出相对于 Eta API 基址的完整路径。15 项均使用 POST，由专用控制器处理。通用 CRUD、任意 Filters、排序、递归查询和导入导出参数在这里不生效。

| 目标 | 方法与路径 | 成功判据 |
| --- | --- | --- |
| 打开个人、团队、共享视图或查找子项 | [POST /drive/query](#查询目录) | 检查 parent_id 和 data |
| 在指定目录创建子目录或建立团队根 | [POST /drive/create](#新建目录) | 取 data[0].id |
| 重命名、移动或切换继承 | [POST /drive/update](#按版本更新) | 刷新 updated_at |
| 给全部命中项应用相同补丁 | [POST /drive/update_by_filters](#按条件更新) | 重新查询范围 |
| 给一个主体设置完整的直接权限位 | [POST /drive/grant](#设置直接授权) | 确认共享结果 |
| 移除指定主体与目标之间的直接权限 | [POST /drive/revoke](#撤销直接授权) | 核对剩余权限 |
| 一次发送完整文件并在目标目录创建逻辑记录 | [POST /drive/upload](#普通上传) | 保存 drive_id |
| 申请秒传、普通上传或分片计划 | [POST /drive/upload/init](#初始化上传) | 按 mode 分支 |
| 发送分片任务中的一片 | [POST /drive/upload/part](#上传单片) | 确认 part_number |
| 恢复任务或确认是否已合并 | [POST /drive/upload/progress](#查询上传进度) | 查看 received 或 drive_id |
| 校验并合并分片，创建逻辑记录 | [POST /drive/upload/complete](#完成分片上传) | 保存 drive_id |
| 根据逻辑文件 ID 申请临时访问地址 | [POST /drive/access](#获取下载或预览地址) | 使用 url |
| 在目标目录创建独立的逻辑副本 | [POST /drive/copy](#复制文件) | 取 data[0].id |
| 按 ID 删除文件或目录 | [POST /drive/delete](#按版本删除) | 回查父目录 |
| 删除全部匹配记录，可显式递归 | [POST /drive/delete_by_filters](#按条件删除) | 回查受影响目录 |

## 请求与响应

- curl 示例中的 ETA_BASE_URL 需包含代理路径前缀，末尾不带斜杠。ETA_AUTHORIZATION 使用当前用户登录返回的 authorization 原值。示例 ID、版本、任务和时间均需换成当前 APP 的实际值。写入示例独立执行，删除与授权操作只在隔离测试数据上验证。
- 除两个二进制接口外，均提交单个 JSON 对象，最多 1 MiB。只传列出的字段，每个字段一次。未知字段、多个对象、顶层 null 返回 400。下文 JSON 表中必填字段均不可为 null，选填字段省略即采用默认值。Go 解码标量 null 通常等同零值，补丁中的 null 等同未提供，不能用于清空。尤其创建目录时 parent_id 为空会请求创建团队根。
- 登录身份决定 APP，不能从请求指定其他 APP。响应和请求中的 ID 均为字符串。响应字段只读，不可据此推断同名字段可写。除明确标注外，响应字段都不会返回 null。
- POST 成功返回 HTTP 200 和 application/json。遵循[公共响应约定](../../api.md)，同时检查 HTTP 状态和 success。失败示例如下。

```json
{"code":"403","message":"Drive 资源不存在或无权操作"}
```

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| code | string | 否 | 成功为 "200"，控制器错误为 HTTP 状态的十进制字符串 |
| success | boolean | 失败省略 | 成功为 true，false 因 omitempty 省略 |
| message | string | 否 | 成功为 ok，失败为原因提示 |
| result | object | 按操作省略 | 失败和无返回数据的成功操作省略，不返回空对象或 null |

## 参数与返回模型

### 权限与命名

当前 APP 内，普通用户通过本人、角色和部门取得直接及继承权限，按位合并。Read 1、Edit 2、Delete 4、Create 8、Usage 16，Admin 31。对象及其祖先逐层计入，遇到 inherit_auth=false 的节点时计入该节点并停止。适用的数据范围还需逐项通过。APP 管理员可在本 APP 绕过对象权限和数据范围校验，受管理操作会记录审计，仍须遵守根节点保护和上传任务归属。业务合同权限不会转为 Drive 授权。

- 名称去掉首尾空白后不得为空、单点、双点或含路径分隔符、NUL。上传还禁止回车和换行。同目录文件与目录共用名称空间，重名自动编号，例如“合同 (2).txt”。保存返回的实际名称。
- 更新仅允许 name、parent_id、inherit_auth。移动要求对象和源目录 Edit、目标目录 Create，扩大继承权限还需对象 Admin。禁止移动到自身或后代。根目录不能通过更新或删除操作修改。
- 条件写入最多三个等值条件，同列一次，多项取交集。不会自动限制到当前页面或用户可见列表。建议显式指定 parent_id 和名称，确认范围再操作。

### 目录页

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| result.parent_id | string | 可省略 | 当前目录或写入目标目录 ID，根列表和团队根创建时省略 |
| result.total | integer | 否 | 筛选后总数，创建或复制为 1 |
| result.data | array<object> | 可为 [] | 当前页条目，未命中时为空数组 |
| result.data[].id | string | 否 | 逻辑 ID，文件时即业务保存的 drive_id |
| result.data[].name | string | 否 | 实际显示名 |
| result.data[].type | integer | 否 | 1 目录，2 文件 |
| result.data[].updated_at | integer | 否 | Unix 毫秒时间戳，不带时区字符串，原样用于版本检查 |
| result.data[].inherit_auth | boolean | 否 | 是否继续向上继承，false 也会返回 |

### 上传结果

| result 下的字段 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| mode | string | 否 | ordinary 普通、reused 秒传、multipart 分片进行中、completed 分片完成 |
| name | string | 否 | 计划中的名称或写入后实际名称 |
| size | integer | 否 | 整文件字节数，可为 0 |
| drive_id | string | 写入前省略 | 持久化的逻辑文件 ID。没有此字段时仍需上传或合并 |
| sha256 | string | 普通上传响应省略 | 计划、秒传和分片结果返回整文件小写十六进制摘要 |
| task_id | string | 仅分片 | 临时任务 ID，与 APP、创建用户、Drive 入口和原目标目录绑定 |
| part_size | integer | 仅分片 | 单片字节数，默认 5 MiB |
| part_count | integer | 仅分片 | 总片数，size 除以 part_size 向上取整 |
| part_concurrency | integer | 仅分片 | 建议并发度，默认 3 |
| expires_at | integer | 仅分片 | Unix 毫秒时间点，无时区字符串。新片确认和合并成功后刷新，默认 24 小时 |
| received | array<integer> | 可省略 | 已确认片号，升序、从 1 起。multipart 缺失视为 []，completed 时省略 |

### 限时地址

| 字段名 | 类型 | 可为空 | 说明 |
| --- | --- | --- | --- |
| result.url | string | 否 | 敏感。代理相对路径按 Eta 基址拼接，绝对 URL 原样使用。不要转发登录凭据 |
| result.mode | string | 否 | proxy 为 File 代理，direct 为存储签名直连 |
| result.expires_at | string | 否 | RFC 3339，含 UTC 的 Z 或时区偏移，可带小数秒。默认 300 秒有效 |

## 查询目录

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 查询目录 |
| 接口描述 | 打开个人、团队、共享视图或查找子项 |
| 请求路径 | /drive/query |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | Read，按授权和数据范围过滤，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| view | string | 是 | 无 | personal 个人根下内容、team 团队根、shared 直接共享给本人的项目、children 目录子项 |
| parent_id | string | 条件必填 | 空串 | 仅 children 传非空目录 ID，其他视图省略或空串 |
| keyword | string | 否 | 空串 | 去首尾空白后在本层名称内按字面子串搜索，空串不限 |
| page_num | integer | 否 | 1 | 从 1 开始，0 用默认值，禁止负数或偏移溢出 |
| page_size | integer | 否 | 20 | 1 至 200，0 用默认值 |

```json
{
  "view": "children",
  "parent_id": "102",
  "keyword": "合同",
  "page_num": 1,
  "page_size": 20
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "parent_id": "102",
    "total": 1,
    "data": [
      {
        "id": "103",
        "name": "合同.txt",
        "type": 2,
        "updated_at": 1700000000100,
        "inherit_auth": true
      }
    ]
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#请求与响应)。result 见[目录页](#目录页)。personal 返回个人根 ID，children 返回所查目录 ID，team 和 shared 省略 parent_id。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 视图、目录类型、分页或 parent_id 组合错误 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 检查入口和目录 Read 权限 | 核对资源与授权，勿绕过权限重试 |
| 500 | "500" | 数据库操作或审计失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

首次 personal 独立事务创建个人根及所有者 Admin，可重复进入。团队入口按可见团队根列举，共享入口仅列本人直接 Read 授权，隐藏父路径。查询在一致快照中先鉴权和搜索再计数、分页，目录优先，其次按名称、ID 排序。不会递归搜索。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/query" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"view":"children","parent_id":"102","keyword":"合同","page_num":1,"page_size":20}'
```

## 新建目录

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 新建目录 |
| 接口描述 | 在指定目录创建子目录或建立团队根 |
| 请求路径 | /drive/create |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 子目录需父目录 Create，团队根仅 APP 管理员，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| data | array<object> | 是 | 无 | 恰好一项 |
| data[].parent_id | string | 子目录必填 | 空串 | 省略或空串表示新建团队根，普通新建必须显式传父目录 |
| data[].name | string | 是 | 无 | 非空目录名，见命名规则 |
| data[].type | integer | 是 | 无 | 固定 1，文件走上传或复制 |

```json
{
  "data": [
    {
      "parent_id": "101",
      "name": "合同",
      "type": 1
    }
  ]
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "parent_id": "101",
    "total": 1,
    "data": [
      {
        "id": "102",
        "name": "合同",
        "type": 1,
        "updated_at": 1700000000000,
        "inherit_auth": true
      }
    ]
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#请求与响应)。result 见[目录页](#目录页)。data 仅一项。取 data[0].id 进入新目录，团队根省略 parent_id。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 数量、类型、名称或父节点类型不合法 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 核对父目录权限或团队根创建资格 | 核对资源与授权，勿绕过权限重试 |
| 500 | "500" | 数据库操作或审计失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

事务内锁定父目录、检查权限、分配名称并写入。新节点默认继承，团队根成员需另行授权。重试可能生成同名编号目录，超时先回查。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/create" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"data":[{"parent_id":"101","name":"合同","type":1}]}'
```

## 按版本更新

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 按版本更新 |
| 接口描述 | 重命名、移动或切换继承 |
| 请求路径 | /drive/update |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 逐项检查对象 Edit 或 Admin，移动另查源目录 Edit 和目标目录 Create，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| data | array<object> | 是 | 无 | 至少一项，每个 ID 只能出现一次 |
| data[].id | string | 是 | 无 | 非空逻辑记录 ID |
| data[].updated_at | integer | 是 | 无 | 来自最近查询的正整数版本，Unix 毫秒 |
| data[].name | string | 可选 | 不改 | 新名称，要求 Edit |
| data[].parent_id | string | 可选 | 不改 | 非空目标目录 ID，按移动规则校验 |
| data[].inherit_auth | boolean | 可选 | 不改 | true 继承，false 中断，要求 Admin |

```json
{
  "data": [
    {
      "id": "103",
      "updated_at": 1700000000100,
      "name": "已签合同.txt"
    }
  ]
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok"
}
```

### G. 响应字段说明

仅返回[公共成功字段](#请求与响应)，省略 result。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 空补丁、重复 ID、修改根目录、目录环或版本格式错误 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 检查对象、源目录、目标目录及扩大授权的权限 | 核对资源与授权，勿绕过权限重试 |
| 409 | "409" | 记录版本变化 | 重新查询并让用户确认，禁止自动扩大操作范围 |
| 500 | "500" | 数据库操作或审计失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

每行至少给出一个有效修改字段。按版本锁定并校验所有记录，事务中逐项应用各自的补丁，检查目录环。任一项失败整批回滚。成功后 updated_at 改变，重新查询实际名称与版本。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/update" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"data":[{"id":"103","updated_at":1700000000100,"name":"已签合同.txt"}]}'
```

## 按条件更新

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 按条件更新 |
| 接口描述 | 给全部命中项应用相同补丁 |
| 请求路径 | /drive/update_by_filters |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 逐项检查对象 Edit 或 Admin，移动另查源目录 Edit 和目标目录 Create，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| filters | array<object> | 是 | 无 | 1 至 3 项，每列一次，全部满足 |
| filters[].column | string | 是 | 无 | parent_id、name 或 type |
| filters[].operator | string | 是 | 无 | 只接受 = |
| filters[].value | string 或 integer | 是 | 无 | 前两列传非空字符串，type 传整数 1 或 2 |
| data | object | 是 | 无 | 单个补丁，至少一个有效字段 |
| data.name | string | 可选 | 不改 | 新名称，要求 Edit |
| data.parent_id | string | 可选 | 不改 | 非空目标目录 ID，按移动规则校验 |
| data.inherit_auth | boolean | 可选 | 不改 | true 继承，false 中断，要求 Admin |

```json
{
  "filters": [
    {
      "column": "parent_id",
      "operator": "=",
      "value": "102"
    },
    {
      "column": "name",
      "operator": "=",
      "value": "合同.txt"
    }
  ],
  "data": {
    "name": "已签合同.txt"
  }
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok"
}
```

### G. 响应字段说明

仅返回[公共成功字段](#请求与响应)，省略 result。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 空条件、重复列、非法补丁、根目录或循环移动 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 核对是否有命中及所有目标的权限 | 核对资源与授权，勿绕过权限重试 |
| 500 | "500" | 数据库操作或审计失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

只支持本页列出的等值条件。锁定所有命中项并逐项鉴权，事务内统一更新。无命中返回 403。没有逐行版本保护，条件可跨目录，重试前重新确认影响范围。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/update_by_filters" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"filters":[{"column":"parent_id","operator":"=","value":"102"},{"column":"name","operator":"=","value":"合同.txt"}],"data":{"name":"已签合同.txt"}}'
```

## 设置直接授权

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 设置直接授权 |
| 接口描述 | 给一个主体设置完整的直接权限位 |
| 请求路径 | /drive/grant |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 目标 Admin，个人根所有者必须保留 Admin，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| id | string | 是 | 无 | 非空文件或目录 ID |
| to_table | string | 是 | 无 | t_user 用户、t_role 角色、t_department 部门 |
| to_id | string | 是 | 无 | 目标主体的非空字符串 ID |
| auth_type | integer | 是 | 无 | 1 至 31 的权限位组合，17 为 Read 加 Usage，31 为 Admin |

```json
{
  "id": "103",
  "to_table": "t_user",
  "to_id": "201",
  "auth_type": 17
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok"
}
```

### G. 响应字段说明

仅返回[公共成功字段](#请求与响应)，省略 result。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 主体类型、成员、权限位非法或试图降低个人根所有者权限 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 检查目标是否存在以及 Admin 权限 | 核对资源与授权，勿绕过权限重试 |
| 500 | "500" | 数据库操作或审计失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

校验当前 APP 内的用户成员关系、角色或部门。事务锁定目标，新增或替换同一主体的直接权限，并记录审计。重复相同值不叠加，变更后清理授权缓存。不会更改祖先授权。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/grant" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"103","to_table":"t_user","to_id":"201","auth_type":17}'
```

## 撤销直接授权

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 撤销直接授权 |
| 接口描述 | 移除指定主体与目标之间的直接权限 |
| 请求路径 | /drive/revoke |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 目标 Admin，不能撤销个人根所有者权限，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| id | string | 是 | 无 | 非空文件或目录 ID |
| to_table | string | 是 | 无 | t_user 用户、t_role 角色、t_department 部门 |
| to_id | string | 是 | 无 | 目标主体的非空字符串 ID |

```json
{
  "id": "103",
  "to_table": "t_user",
  "to_id": "201"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok"
}
```

### G. 响应字段说明

仅返回[公共成功字段](#请求与响应)，省略 result。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 主体字段错误、额外传入 auth_type 或撤销个人根所有者权限 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 检查目标及 Admin 权限 | 核对资源与授权，勿绕过权限重试 |
| 500 | "500" | 数据库操作或审计失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

事务内锁定目标并删除指定直接授权，记录审计并失效缓存。主体已离开 APP 也可撤权。重复调用可成功，父目录、部门、角色授予的权限仍有效。已签发的临时链接可能仍有效。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/revoke" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"103","to_table":"t_user","to_id":"201"}'
```

## 上传和续传

使用同一目录 102。分片示例假设资料.bin 为 51 MiB 全零文件，前十片各 5 MiB，最后一片 1 MiB。实际以服务器计划为准。除了任务归属，每一步还重新检查目录 Create。上传不会授予 File 直传绑定资格。

## 普通上传

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 普通上传 |
| 接口描述 | 一次发送完整文件并在目标目录创建逻辑记录 |
| 请求路径 | /drive/upload |
| 请求方式 | POST |
| Content-Type | application/octet-stream |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 目标目录 Create，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/octet-stream |
| Content-Length | integer | 是 | 原始文件总字节数，浏览器发送 File 时自动设置 |

### C. Path Parameters

无。

### D. Query Parameters

每项只传一次，重复时取首值。

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| parent_id | string | 是 | 无 | 非空目标目录 ID |
| name | string | 是 | 无 | 非空单个文件名，URL 编码 |
| sha256 | string | 否 | 空串 | 整文件 64 位十六进制摘要，省略或空串时仅由服务端计算 |

### E. Request Body

发送完整文件字节，不使用 FormData 或 Base64。示例正文为三个字节 abc。

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "ordinary",
    "drive_id": "103",
    "name": "合同.txt",
    "size": 3
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#请求与响应)。result 见[上传结果](#上传结果)。仅返回 mode、drive_id、name、size。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 名称、媒体类型、摘要、文件大小或 MIME 策略不符 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 检查目录是否存在、是否具备 Create | 核对资源与授权，勿绕过权限重试 |
| 500 | "500" | 存储、任务或数据库操作失败 | 保留请求上下文，先核对实际结果 |
| 503 | "503" | 提交结果待确认 | 回查目录，避免新增副本 |

### I. 业务逻辑说明

默认最大普通上传阈值 50 MiB，另受文件大小和类型策略限制。先检查目录 Create，再流式写入。提交时重新鉴权，在 File 事务中创建逻辑记录。重复提交即使内容去重也新增记录。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/upload?parent_id=102&name=%E5%90%88%E5%90%8C.txt" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/octet-stream" \
  --data-binary 'abc'
```

## 初始化上传

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 初始化上传 |
| 接口描述 | 申请秒传、普通上传或分片计划 |
| 请求路径 | /drive/upload/init |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 目标目录 Create，秒传另需可用源文件 Read 和 Usage，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| parent_id | string | 是 | 无 | 目标目录的非空字符串 ID，每次都传原目录 |
| name | string | 是 | 无 | 单个文件名，禁止路径和换行 |
| size | integer | 是 | 无 | 整文件字节数，0 至 2⁶³−2，受配置上限限制 |
| sha256 | string | 是 | 无 | 整文件 64 位十六进制 SHA-256，可含大写字母 |

```json
{
  "parent_id": "102",
  "name": "资料.bin",
  "size": 53477376,
  "sha256": "71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5"
}
```

### F. Response

HTTP 200，application/json。下例依次为该大文件的分片计划，以及其他请求中小文件的普通计划和秒传命中结果。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "multipart",
    "name": "资料.bin",
    "size": 53477376,
    "sha256": "71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5",
    "task_id": "501",
    "part_size": 5242880,
    "part_count": 11,
    "part_concurrency": 3,
    "expires_at": 1893456000000
  }
}
```

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "ordinary",
    "name": "合同.txt",
    "size": 3,
    "sha256": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
  }
}
```

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "reused",
    "name": "合同 (2).txt",
    "size": 3,
    "sha256": "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
    "drive_id": "104"
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#请求与响应)。result 见[上传结果](#上传结果)。multipart 保存 task_id，ordinary 再发整文件，reused 已创建逻辑记录，直接保存 drive_id。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 文件名、大小、摘要或上传配置不合法 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 核对目录写入权及提交时的源文件权限 | 核对资源与授权，勿绕过权限重试 |
| 500 | "500" | 存储、任务或数据库操作失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

在当前 APP 按大小和摘要寻找可使用的逻辑文件，校验源权限和数据范围。仅知道摘要仍需传字节。秒传时事务内复核权限并写入新记录。未命中时按阈值分流，小文件不建任务，大文件保存计划。重复初始化可能新增任务或文件。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/upload/init" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"parent_id":"102","name":"资料.bin","size":53477376,"sha256":"71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5"}'
```

## 上传单片

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 上传单片 |
| 接口描述 | 发送分片任务中的一片 |
| 请求路径 | /drive/upload/part |
| 请求方式 | POST |
| Content-Type | application/octet-stream |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 原目录 Create，任务限定当前 APP、用户和目标目录，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/octet-stream |

### C. Path Parameters

无。

### D. Query Parameters

每项只传一次，重复时取首值。

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| parent_id | string | 是 | 无 | 目标目录的非空字符串 ID，每次都传原目录 |
| task_id | string | 是 | 无 | 非空，取初始化返回的分片任务 ID |
| part_number | integer | 是 | 无 | 十进制整数，1 至 part_count |

### E. Request Body

发送单片原始字节。第 n 片从 (n−1) × part_size 开始，长度为 min(part_size, size−起点)，不能额外附加表单字段。

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "part_number": 1
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#请求与响应)。result.part_number 为非空 integer，表示已确认的片号。仍需合并。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 媒体类型、长度、片号无效或已完成 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 恢复原目录 Create 权限后再查询进度 | 核对资源与授权，勿绕过权限重试 |
| 404 | "404" | 任务不存在、入口或归属不符、结果已移出原目录 | 核对目录、用户和任务状态 |
| 410 | "410" | 任务过期 | 确认结果后重新初始化 |
| 409 | "409" | 同片号已写入不同内容 | 核实源文件，必要时重建任务 |
| 500 | "500" | 存储、任务或数据库操作失败 | 保留请求上下文，先核对实际结果 |
| 503 | "503" | 提交结果待确认 | 先查 progress 再决定是否重传 |

### I. 业务逻辑说明

允许乱序及并发。先登记临时对象，再写入并锁定任务确认。只有新片确认会续期。同片号相同内容可重传，不同内容冲突且保留原片。失败时尝试释放临时对象，未释放的保留清理依据。

### J. 调用示例

```bash
dd if=sample.bin of=part-1.bin bs=5242880 count=1
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/upload/part?parent_id=102&task_id=501&part_number=1" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/octet-stream" \
  --data-binary @part-1.bin
```

## 查询上传进度

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 查询上传进度 |
| 接口描述 | 恢复任务或确认是否已合并 |
| 请求路径 | /drive/upload/progress |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 原目录 Create，任务限定当前 APP、用户和目标目录，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| parent_id | string | 是 | 无 | 目标目录的非空字符串 ID，每次都传原目录 |
| task_id | string | 是 | 无 | 非空，取初始化返回的分片任务 ID |

```json
{
  "parent_id": "102",
  "task_id": "501"
}
```

### F. Response

HTTP 200，application/json。下例依次为进行中和完成后的响应。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "multipart",
    "name": "资料.bin",
    "size": 53477376,
    "sha256": "71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5",
    "task_id": "501",
    "part_size": 5242880,
    "part_count": 11,
    "part_concurrency": 3,
    "expires_at": 1893456000000,
    "received": [
      1,
      2,
      4
    ]
  }
}
```

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "completed",
    "name": "资料.bin",
    "size": 53477376,
    "sha256": "71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5",
    "task_id": "501",
    "part_size": 5242880,
    "part_count": 11,
    "part_concurrency": 3,
    "expires_at": 1893456100000,
    "drive_id": "105"
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#请求与响应)。result 见[上传结果](#上传结果)。multipart 时依据 received 补片，completed 时取 drive_id。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 缺少目录、任务 ID 或计划异常 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 检查原目录访问权限 | 核对资源与授权，勿绕过权限重试 |
| 404 | "404" | 任务不存在、入口或归属不符、结果已移出原目录 | 核对目录、用户和任务状态 |
| 410 | "410" | 任务过期 | 确认结果后重新初始化 |
| 500 | "500" | 存储、任务或数据库操作失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

只读，不续期。查询时重新检查原目录权限。已合并时按任务、物理引用和原目录回查逻辑文件。已移动或删除可能返回 404。所有片已收到仍须合并。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/upload/progress" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"parent_id":"102","task_id":"501"}'
```

## 完成分片上传

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 完成分片上传 |
| 接口描述 | 校验并合并分片，创建逻辑记录 |
| 请求路径 | /drive/upload/complete |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 原目录 Create，任务限定当前 APP、用户和目标目录，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| parent_id | string | 是 | 无 | 目标目录的非空字符串 ID，每次都传原目录 |
| task_id | string | 是 | 无 | 非空，取初始化返回的分片任务 ID |

```json
{
  "parent_id": "102",
  "task_id": "501"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "mode": "completed",
    "name": "资料.bin",
    "size": 53477376,
    "sha256": "71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5",
    "task_id": "501",
    "part_size": 5242880,
    "part_count": 11,
    "part_concurrency": 3,
    "expires_at": 1893456100000,
    "drive_id": "105"
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#请求与响应)。result 见[上传结果](#上传结果)。mode 为 completed，含任务参数及 drive_id，省略 received。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 摘要、大小、类型或任务字段错误 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 检查原目录及提交时的 Create 权限 | 核对资源与授权，勿绕过权限重试 |
| 404 | "404" | 任务不存在、入口或归属不符、结果已移出原目录 | 核对目录、用户和任务状态 |
| 410 | "410" | 任务过期 | 确认结果后重新初始化 |
| 409 | "409" | 分片未齐 | 查询进度并补片 |
| 500 | "500" | 存储、任务或数据库操作失败 | 保留请求上下文，先核对实际结果 |
| 503 | "503" | 提交结果待确认 | 先查 progress 再决定是否重传 |

### I. 业务逻辑说明

锁定任务并按片号校验合并。去重、逻辑记录、上传记录和结果同事务提交。提交后清理临时片。摘要不符会使任务失效。原目录中的有效任务并发或重复完成返回同一 drive_id，重放不再创建记录。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/upload/complete" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"parent_id":"102","task_id":"501"}'
```

## 获取下载或预览地址

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 获取下载或预览地址 |
| 接口描述 | 根据逻辑文件 ID 申请临时访问地址 |
| 请求路径 | /drive/access |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 文件 Read 和 Usage，受数据范围限制，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| id | string | 是 | 无 | 非空逻辑文件 ID，拒绝目录和额外的 file_id 字段 |
| purpose | string | 是 | 无 | download 下载，preview 预览 |
| mode | string | 否 | 空串 | 省略或空串自动选择，proxy 走 File，direct 强制存储直签，不接受 auto 字面量 |

```json
{
  "id": "103",
  "purpose": "download",
  "mode": "proxy"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "url": "/file/content?token=REDACTED",
    "mode": "proxy",
    "expires_at": "2030-01-01T00:05:00Z"
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#请求与响应)。见[限时地址](#限时地址)。响应头 Cache-Control 为 no-store。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 用途、模式或 ID 非法，本地存储强制 direct | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 检查文件、Read、Usage 和数据范围 | 核对资源与授权，勿绕过权限重试 |
| 500 | "500" | 授权存储、签名、物理文件读取或审计失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

服务端先在当前 APP 查逻辑文件并校验权限，再签发地址。每次申请都重新授权。自动模式在存储具备签名能力时使用直签，否则使用 File。代理签发写入 Redis，有效期内可多次读取。禁止记录链接。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/access" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"103","purpose":"download","mode":"proxy"}'
```

## 复制与删除

以下示例互相独立。删除不会检查合同引用，原 drive_id 删除后不能重新签发。独立副本、物理文件及原有临时链接的有效期不受影响。没有回收站。

## 复制文件

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 复制文件 |
| 接口描述 | 在目标目录创建独立的逻辑副本 |
| 请求路径 | /drive/copy |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 源文件 Read 和 Usage，目标目录 Create，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| id | string | 是 | 无 | 源逻辑文件 ID，不能是目录 |
| parent_id | string | 是 | 无 | 目标目录的非空字符串 ID，每次都传原目录 |
| name | string | 否 | 源名称 | 空串也沿用源名，非空时遵循命名规则 |

```json
{
  "id": "103",
  "parent_id": "102"
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok",
  "result": {
    "parent_id": "102",
    "total": 1,
    "data": [
      {
        "id": "104",
        "name": "合同 (2).txt",
        "type": 2,
        "updated_at": 1700000000200,
        "inherit_auth": true
      }
    ]
  }
}
```

### G. 响应字段说明

顶层见[公共响应](#请求与响应)。result 见[目录页](#目录页)。仅返回新文件一项。使用 data[0].id。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 参数缺失、名称非法或目标不是目录 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 检查源文件及目标权限 | 核对资源与授权，勿绕过权限重试 |
| 500 | "500" | 数据库操作或审计失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

事务锁定源文件和目标目录，复用物理内容。副本使用新的 ID，默认继承目标目录权限，不复制源直接授权或上传任务。重复调用会再创建副本。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/copy" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"id":"103","parent_id":"102"}'
```

## 按版本删除

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 按版本删除 |
| 接口描述 | 按 ID 删除文件或目录 |
| 请求路径 | /drive/delete |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 每个目标及递归涉及的全部后代都需要 Delete，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| data | array<object> | 是 | 无 | 至少一项，每个 ID 只能出现一次 |
| data[].id | string | 是 | 无 | 非空逻辑记录 ID |
| data[].updated_at | integer | 是 | 无 | 来自最近查询的正整数版本，Unix 毫秒 |
| recursive | boolean | 否 | false | 非空目录必须显式传 true，递归影响所有后代 |

```json
{
  "data": [
    {
      "id": "104",
      "updated_at": 1700000000200
    }
  ]
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok"
}
```

### G. 响应字段说明

仅返回[公共成功字段](#请求与响应)，省略 result。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 空数组、重复 ID、版本无效或根目录 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 记录不存在或目标、后代缺少 Delete | 核对资源与授权，勿绕过权限重试 |
| 409 | "409" | 非空目录未显式递归或版本过期 | 重新查询并让用户确认，禁止自动扩大操作范围 |
| 500 | "500" | 数据库操作或审计失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

仅显式提交的记录检查版本。非空目录须 recursive=true。递归锁定后代并逐项授权，任一失败整批回滚。删除记录和直接授权后清理缓存。重复删除原 ID 返回 403。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/delete" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"data":[{"id":"104","updated_at":1700000000200}]}'
```

## 按条件删除

### A. 接口基本信息

| 项目 | 说明 |
| --- | --- |
| 接口名称 | 按条件删除 |
| 接口描述 | 删除全部匹配记录，可显式递归 |
| 请求路径 | /drive/delete_by_filters |
| 请求方式 | POST |
| Content-Type | application/json |
| 认证要求 | 当前 APP 登录凭据 |
| 权限要求 | 每个目标及递归涉及的全部后代都需要 Delete，详见[权限与命名](#权限与命名) |
| 接口状态 | 已验证 |

### B. 请求 Headers

| 参数名 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| Authorization | string | 是 | 原样传登录返回的 authorization，敏感 |
| Content-Type | string | 是 | application/json |

### C. Path Parameters

无。

### D. Query Parameters

无。

### E. Request Body

| 参数名 | 类型 | 必填 | 默认值 | 说明 |
| --- | --- | --- | --- | --- |
| filters | array<object> | 是 | 无 | 1 至 3 项，每列一次，全部满足 |
| filters[].column | string | 是 | 无 | parent_id、name 或 type |
| filters[].operator | string | 是 | 无 | 只接受 = |
| filters[].value | string 或 integer | 是 | 无 | 前两列传非空字符串，type 传整数 1 或 2 |
| recursive | boolean | 否 | false | 非空目录必须显式传 true，递归影响所有后代 |

```json
{
  "filters": [
    {
      "column": "parent_id",
      "operator": "=",
      "value": "102"
    },
    {
      "column": "name",
      "operator": "=",
      "value": "合同.txt"
    }
  ],
  "recursive": false
}
```

### F. Response

HTTP 200，application/json。

```json
{
  "code": "200",
  "success": true,
  "message": "ok"
}
```

### G. 响应字段说明

仅返回[公共成功字段](#请求与响应)，省略 result。

### H. 错误处理

| HTTP 状态码 | 业务错误码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| 400 | "400" | 空条件、重复字段、非法类型或根目录 | 修正请求后重试 |
| 401 | "401" | 未登录或身份失效 | 重新登录原 APP |
| 403 | "403" | 检查命中范围和全部后代权限 | 核对资源与授权，勿绕过权限重试 |
| 409 | "409" | 非空目录未显式递归 | 重新查询并让用户确认，禁止自动扩大操作范围 |
| 500 | "500" | 数据库操作或审计失败 | 保留请求上下文，先核对实际结果 |

### I. 业务逻辑说明

按等值交集锁定起始项，不检查版本。recursive=true 时后代无需匹配 filters。一次事务内校验整批并清除逻辑记录及直接授权。没有命中也返回 403。重放可能删除新匹配项。

### J. 调用示例

```bash
curl --fail-with-body -X POST "$ETA_BASE_URL/drive/delete_by_filters" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/json" \
  --data '{"filters":[{"column":"parent_id","operator":"=","value":"102"},{"column":"name","operator":"=","value":"合同.txt"}],"recursive":false}'
```

## 实现与验证依据

[路由及绑定](../../../pkg/module/drive/http.go) · [目录测试](../../../pkg/module/drive/routes_test.go) · [上传与访问测试](../../../pkg/module/file/drive_test.go) · [删除测试](../../../pkg/module/drive/delete_test.go) · [模拟合同测试](../../../pkg/module/file/contract_test.go)

已验证指核心路径通过 HTTP 或服务层集成测试。示例中的时间和标识已替换。[跨 APP 与故障测试](../../../pkg/module/file/drive_isolation_test.go)验证两个 APP 使用同一用户时的请求隔离、上传事务回滚、重试和失败审计。外部存储故障、提交不确定和审计存储自身不可用未逐项注入，相关错误依据处理器说明。
