# Drive 文件与目录使用指南

需要“我的文件”、团队目录、共享或附件选择器时，用 Drive 管理逻辑记录，业务保存 **drive_id**。文件内容由 File 存储。同一份内容可有多个名称和不同的访问权限。删除某个逻辑记录后，引用它的合同无法再通过该 ID 签发新链接。希望附件独立于目录生命周期时，先看 [File 直传指南](../file/readme.md)。

[15 个接口及 curl 示例](api.md) · [浏览器接入代码](examples.md) · [Go 后端集成](development.md) · [权限矩阵](../../../specs/drive/permissions.md)

| 任务 | 从哪里开始 | 完成标志 |
| --- | --- | --- |
| 建一个合同目录，上传小文件 | [个人目录与普通上传](#个人目录与普通上传) | 在新目录看到同一 drive_id |
| 大文件、秒传、断点恢复 | [按计划上传](#按计划上传) | 返回 drive_id，清除任务 |
| 给同事共享、取消共享 | [团队与共享](#团队与共享) | 用对方账号核对实际权限 |
| 改名、移动、复制、删除 | [管理文件和目录](#管理文件和目录) | 回查实际名称、版本和所在目录 |
| 下载、预览、选作附件 | [访问与绑定](#访问与绑定) | 当前业务授权后可读取文件 |

## 个人目录与普通上传

示例把合同.txt 放进“我的文件 / 合同”。先登录目标 APP。路径拼在 Eta API 基址后，所有请求都用 POST，Authorization 原样传登录响应的 authorization。除上传字节外使用 application/json。检查 HTTP 200 和 success 为 true 后再取 result。下列 ID 仅示意，实际使用服务端返回的字符串。

### 第 1 步　找到个人根目录

向 [查询目录](api.md#查询目录) 发送 POST /drive/query。

```json
{"view":"personal"}
```

首次调用会建立个人根目录。保存 result.parent_id，假设为 "101"。result.data 是当前页子项，type 为 1 表示目录，2 表示文件。若已有“合同”目录，直接取该行 id 跳到第 3 步。注意查询可能分页。

### 第 2 步　新建合同目录

向 [新建目录](api.md#新建目录) 发送 POST /drive/create。

```json
{"data":[{"parent_id":"101","name":"合同","type":1}]}
```

取 result.data[0].id 作为新目录 ID，示例为 "102"。result.parent_id 仍是上级目录 "101"。重名会在名称末尾自动编号。普通新建必须选中父目录，省略 parent_id 表示请求创建团队根。

### 第 3 步　发送整个文件

确定文件在普通上传阈值以内时可跳过 init。默认阈值为 50 MiB，未知时使用[按计划上传](#按计划上传)。以下 curl 将三个字节 abc 上传到目录 102，参数 name 是“合同.txt”的 URL 编码。环境变量填写自己的服务基址和登录凭据。

```bash
curl --fail-with-body "$ETA_BASE_URL/drive/upload?parent_id=102&name=%E5%90%88%E5%90%8C.txt" \
  -H "Authorization: $ETA_AUTHORIZATION" \
  -H "Content-Type: application/octet-stream" \
  --data-binary 'abc'
```

发送本地文件时使用 `--data-binary @合同.txt`。不要包装成表单。若收到以下响应，保存 "103" 及实际名称。

```json
{"code":"200","success":true,"message":"ok","result":{"mode":"ordinary","drive_id":"103","name":"合同.txt","size":3}}
```

### 第 4 步　确认结果

向 /drive/query 发送以下请求。找到 id 等于 "103" 的文件，记录它的 updated_at，后续按版本修改或删除需要这个值。普通上传超时先回查目录，重复请求可能生成第二条记录。

```json
{"view":"children","parent_id":"102","keyword":"合同","page_num":1,"page_size":20}
```

## 按计划上传

整个流程使用同一 APP、用户和原目录。每一步都要有该目录的 Create 权限。下面以 51 MiB 全零文件“资料.bin”为例，真实文件必须重新计算摘要。

1. **申请计划**。向 [POST /drive/upload/init](api.md#初始化上传) 提交文件信息。size 是总字节数，sha256 是整文件摘要。

```json
{"parent_id":"102","name":"资料.bin","size":53477376,"sha256":"71c6d5fd8dd1da3cf57350f89797980a8667e35d1db9342f5924c283128bcec5"}
```

2. **根据 mode 选择分支**。reused 已完成秒传，直接保存 drive_id。ordinary 尚未上传，按上面的第 3 步发送整个文件。multipart 则保存 task_id、目录和文件信息。仅知道摘要无法秒传，还需要对匹配的源文件有 Read 和 Usage。
3. **逐片发送**。假设 task_id 为 "501"，每片 5 MiB，共 11 片。向 [POST /drive/upload/part](api.md#上传单片) 传查询参数 `parent_id=102&task_id=501&part_number=1`，正文为第一片原始字节。收到 part_number 后继续。前 10 片各 5 MiB，最后一片 1 MiB。按实际 part_size、part_count 和 part_concurrency 执行。
4. **合并**。向 [POST /drive/upload/complete](api.md#完成分片上传) 提交下面的 JSON。收到 completed 和 drive_id 后清除本地任务，回查目录。不能用 task_id 绑定业务。

```json
{"parent_id":"102","task_id":"501"}
```

### 断点续传

1. 重新选中原文件，用上面的相同 JSON 请求 [POST /drive/upload/progress](api.md#查询上传进度)。不要先重复 init。
2. 已有 drive_id 就结束。否则核对文件名、大小和摘要。received 为 [1,2,4] 时，补传第 3 片和第 5 至 11 片，然后再 complete。
3. 403 先核对授权。404 核对账号、目录和任务，已完成文件也可能移走或删除。410 表示任务过期，清除本地任务再初始化。409 先检查缺片或冲突，503 先查进度。默认新片确认后有效期刷新为 24 小时。

## 团队与共享

1. 使用 team 查看可见团队根，或使用 shared 查看直接共享给本人的项目。二者均不传 parent_id。打开目录时切到 children 并传该行 id。
2. APP 管理员建立团队根时向 /drive/create 提交 `{"data":[{"name":"法务部","type":1}]}`。创建后再向成员授权。团队根不代表全员可见。
3. 在文件“合同.txt”上给用户 201 [设置直接授权](api.md#设置直接授权)，发送 POST /drive/grant。17 由 Read 1 和 Usage 16 组成。再次授权会替换该主体的原直接权限。

```json
{"id":"103","to_table":"t_user","to_id":"201","auth_type":17}
```

4. 用户 201 从 shared 打开并下载。取消共享时向 [POST /drive/revoke](api.md#撤销直接授权) 提交相同的前三项，去掉 auth_type。若对方仍能访问，检查父目录、角色和部门授权。旧链接可能仍在有效期内。

## 管理文件和目录

| 操作 | 步骤与注意事项 |
| --- | --- |
| [改名或移动](api.md#按版本更新) | 先取得 id、updated_at，再提交 name 或 parent_id。移动需对象与源目录 Edit、目标目录 Create。扩大继承权限时还需对象 Admin。409 时刷新并重新确认 |
| [修改继承](api.md#按版本更新) | 用对象 Admin 传 inherit_auth=false 中断继承。确认仍有直接授权，避免失去入口 |
| [复制文件](api.md#复制文件) | 提交源文件 id 和目标 parent_id。保存新 data[0].id。副本继承目标目录权限，源直接授权不随之复制 |
| [删除](api.md#按版本删除) | 先提示附件失效风险，再提交 id 和 updated_at。非空目录须显式确认 recursive=true。任一后代无 Delete，整批回滚 |
| [条件更新](api.md#按条件更新)或[条件删除](api.md#按条件删除) | 先核实真实范围。条件只支持 parent_id、name、type 的等值交集，作用于全部命中项，不受当前页限制 |

## 访问与绑定

1. Drive 页面下载时向 [POST /drive/access](api.md#获取下载或预览地址) 提交 `{"id":"103","purpose":"download"}`，预览将 purpose 改为 preview。需要 Read 和 Usage。
2. 读取 result.url。代理相对路径拼接 Eta 基址，完整 URL 原样打开。不要向第三方附加登录凭据。链接默认 300 秒内可多次使用，到期重新申请。当前代理按附件返回，尚未接入 kkFileView。
3. 合同表单选择已有文件时取该行 id，上传新文件时取 drive_id。业务表单保存同一个逻辑 ID，例如 `{"drive_id":"103"}`。合同后端校验新增关联，后续预览和下载由合同自己的接口授权。详见[合同附件的生命周期](development.md#合同附件的生命周期)。
