# Drive 技术架构

[模块入口](readme.md) · [需求总览](../readme.md) · [任务清单](tasks.md)

## 逻辑目录与物理存储

数据库维护逻辑目录的层级、文件显示名称、所属目录及文件与存储对象的对应关系。存储服务负责保存文件内容。用户看到的目录路径与文件的物理存储路径相互独立。

例如，将“合同/销售合同.pdf”移到“归档/销售合同.pdf”，只需更新数据库中的目录关系。重命名文件或移动整个目录时，也无需移动或复制底层文件。

## 业务流程

1. [认证中间件](../../pkg/eta/middleware/auth.go) 建立用户和 APP 上下文。Drive 按[权限规则](permissions.md)管理逻辑记录。
2. 上传前校验父目录 Create，通过 [File 上传](../file/upload.md)获得文件 ID。提交时复核写入和文件使用资格，创建 `t_drive` 记录。复制时可以引用同一份已授权的物理内容。
3. 从 Drive 页面发起的读取、下载和后续预览以 `t_drive.id` 为入口。通过 Read 与 Usage 校验后，Drive 取出当前记录的 `file_id`，调用 [File 签发函数](../file/design.md#文件下载与预览授权)。客户端使用返回地址取流。
4. 删除逻辑记录不能直接删除物理对象。合同和其他模块可能仍引用该文件。

```mermaid
sequenceDiagram
    participant U as 用户
    participant D as Drive
    participant F as File
    U->>D: 申请上传到目录
    D->>D: 校验 Create
    D->>F: 使用上传服务
    F-->>D: 返回 t_file.id
    D->>D: 复核权限并建立逻辑记录
    D-->>U: 返回 t_drive.id
    U->>D: 凭逻辑 ID 申请访问
    D->>D: 校验 Read 与 Usage，无权即拒绝
    D->>F: 以关联的 file_id 申请 URL
    F-->>D: File 地址或存储预签名地址
    D-->>U: 返回临时 URL
```

## 其他业务引用 Drive 文件

以合同为例，前端打开 Drive 选择器时，列表、上传和文件选择受 Drive 规则约束。合同保存关联时独立校验目标写入权限及来源资格。已建立的关联用于后续申请，合同页面无需再查询 Drive 列表。

```mermaid
sequenceDiagram
    participant U as 李四
    participant D as Drive HTTP 接口
    participant C as 合同 HTTP 接口
    participant G as Drive 内部函数
    participant F as File 内部函数
    U->>D: 请求 D001
    D-->>U: 缺少 Drive 权限，拒绝
    U->>C: 请求 C001 的附件 A001
    C->>C: 校验操作权限及 A001 属于 C001
    alt 保存 drive_id
        C->>G: 使用附件记录中的 D001
        G->>F: 解析当前 APP 内的 file_id 并签发
        F-->>G: 临时 URL
        G-->>C: 临时 URL
    else 保存 file_id
        C->>F: 以附件记录的 file_id 签发
        F-->>C: 临时 URL
    end
    C-->>U: 返回临时 URL
```

两条路径均以合同授权通过为前提。授权失败时合同直接拒绝，没有其他入口作为回退。见[跨入口验收](permissions.md#跨入口验收)。Drive 删除只清除逻辑记录与直接授权，不维护业务引用映射。已删除的 drive_id 无法重新签发。独立副本、直接使用 file_id 的业务和有效期内的链接不受影响。物理回收与版本策略另议。

实际取流与[预览时序](../file/design.md#预览时序图)由 File 统一维护。
