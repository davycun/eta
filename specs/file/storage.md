# File 存储设计

[模块入口](readme.md) · [技术架构](design.md) · [开发任务](tasks.md)

## 改造边界

在 `pkg/common/storage` 内逐步抽取驱动，兼容现有 `StoreSvc` 调用和 [Storage HTTP 路由](../../pkg/module/storage/init.go)。File 通过驱动访问物理内容，Drive 通过 File 存取文件。Storage 基础能力已进入实现，File 业务接口尚未发布。

| 现状 | 改造方式 |
| --- | --- |
| [StoreSvc](../../pkg/common/storage/service.go) 根据平台分支读写，接收或返回完整字节数组 | 拆分 Local、MinIO 和阿里云 OSS 原生驱动。旧方法保留签名并逐步委托给新接口。 |
| [Storage.Platform](../../pkg/common/storage/entity.go) 有固定取值范围 | 兼容原平台名，新配置通过注册表解析驱动并由对应工厂校验参数。 |
| 管理员校验、预签名和对象操作依赖请求上下文 | 旧服务保留管理员检查、公共目录规则与代理路径处理。驱动仅处理对象，接受标准 context，供请求和后台任务调用。 |
| [现有配置](../../pkg/module/setting/config_storage.go) 表示单个存储实例 | 在同一个 setting 配置中支持多个命名实例，保留旧字段读取能力，无需建立 t_storage。 |

## 驱动契约

驱动负责协议实现，实例绑定具体配置，对象键标识实例内的内容。接口定义见 [driver.go](../../pkg/common/storage/driver.go)。

```go
type ObjectInfo struct {
    Size int64
    ContentType string
}

type Driver interface {
    Put(ctx context.Context, key string, reader io.Reader, size int64) error
    Open(ctx context.Context, key string) (io.ReadCloser, error)
    Delete(ctx context.Context, key string) error
    Stat(ctx context.Context, key string) (*ObjectInfo, error)
}

type Factory func(config json.RawMessage) (Driver, error)
```

- 调用方负责关闭 Open 返回的流。驱动应处理取消和中途失败，避免把整个对象读入内存。上传时服务端核对实际字节数，不能信任客户端摘要。
- 由服务端生成对象键，按 APP 隔离命名空间。统一约定由实例处理根目录或前缀，防止重复拼接。Local 拒绝绝对路径、目录穿越和越界符号链接。
- 对象不存在、配置不可用和临时读写失败应可区分。清理重试时确认对象已不存在可视为删除完成。
- 目录由数据库维护。预签名、列举对象、范围读取、分片上传和存储端复制采用可选接口。驱动缺少可选能力时，基础上传下载仍应可用。
- File 受保护对象与现有公共及通用存储接口隔离。[文件读取](design.md#文件下载与预览授权)按[签发模式](design.md#签发模式)选择 Eta 代理或第三方存储直读。只有通过授权后才能调用驱动签发临时读取地址。不得返回存储密钥或公开本地路径。File 地址按[临时 Token 有效期配置](design.md#有效期配置)校验，直连地址由存储服务校验。

## 分片兼容方案

[第一期分片上传与续传](upload.md)由 Eta 对客户端提供，驱动原生分片能力可选。建议基础驱动通过 Put 持久化独立临时分片，由 Eta 按序 Open，边读边校验并以流写入最终对象。关闭各分片流并清理临时键，避免在内存中拼接整个文件。多个服务节点需能访问同一任务的暂存内容。

若使用存储原生分片，仍须保证服务端完成整文件校验、进度恢复和过期回收。客户端直接上传到存储留到后续阶段。

## 驱动注册与扩展

[注册表](../../pkg/common/storage/driver.go)、[Local](../../pkg/common/storage/local.go)、[MinIO](../../pkg/common/storage/minio.go)、[阿里云 OSS](../../pkg/common/storage/oss.go) 目前同属 storage 包，分别维护在独立文件中。内置驱动无需启动注册，旧版 StoreSvc 和后台任务均可使用。两种远端驱动额外实现可选 ReadPresigner 接口。

第三方项目实现上述四个方法后，在自己的初始化代码注册工厂。示例假设业务包已提供 CompanyStorage、CompanyConfig 和构造函数。

```go
var _ storage.Driver = (*CompanyStorage)(nil)

func NewCompanyStorage(raw json.RawMessage) (storage.Driver, error) {
    var cfg CompanyConfig
    if err := json.Unmarshal(raw, &cfg); err != nil {
        return nil, err
    }
    return newCompanyClient(cfg)
}

func init() {
    if err := storage.Register("company", NewCompanyStorage); err != nil {
        panic(err)
    }
}
```

注册发生在应用加载配置前。重复驱动名不得静默覆盖。按实例的 driver 查找工厂，只传该实例的 config。驱动未注册或参数不合法时报告具体实例，避免输出凭据。

## 多实例配置

采用方案 A，通过每个 APP 的 setting 管理实例。以下结构用于 Go 侧的 ResolveStorage。示例中的 company 需要业务项目注册。原 /storage 接口仍读取顶层平台配置，兼容部署应保留原有顶层字段。

```json
{
  "default_code": "primary",
  "instances": {
    "primary": {
      "driver": "local",
      "config": { "root_folder": "/data/eta/primary" }
    },
    "archive": {
      "driver": "minio",
      "config": {
        "platform": "minio",
        "endpoint": "https://objects.example.com",
        "bucket": "archive",
        "region": "us-east-1",
        "https": true,
        "access_key_env": "ETA_STORAGE_ARCHIVE_ACCESS",
        "secret_key_env": "ETA_STORAGE_ARCHIVE_SECRET"
      }
    },
    "internal": {
      "driver": "company",
      "config": { "endpoint": "https://storage.example.com" }
    }
  }
}
```

1. 仅有旧配置时，将原配置解释为名为 `default` 的实例。保留已有路径、公共目录、代理前缀及预签名参数语义。迁移至多实例时保留历史编码和对应的存储位置。
2. 新内容按当前 APP 的默认编码选实例。上传开始时固定选择，提交时将实际位置写入 [t_file](database.md)。命中去重时复用原记录，跨实例不额外复制。
3. 读取、删除和清理按记录的 `storage_code` 查找。默认值从 primary 改为 archive 后，旧文件仍由 primary 提供。找不到原实例时明确报错，不回退到其他实例。
4. 实例编码在 APP 内唯一。有引用时不能删除实例，也不能把编码重新指向另一存储空间。允许在保持对象位置的前提下轮换凭据。配置缓存按 APP 和实例隔离，配置变更后刷新。
5. 配置读取、更新和密钥访问须受控。普通前端、公开示例和日志不应包含访问密钥。内置远端实例支持通过 access_key_env 和 secret_key_env 引用 ETA_STORAGE_ 前缀的进程环境变量。指定变量后优先读取变量，缺失时初始化失败。仅允许受信任的部署人员维护实例配置。

## 实现范围

- [ResolveStorage](../../pkg/module/setting/config_storage.go) 按传入的配置快照解析实例，不额外缓存客户端。空编码表示选取当前默认值。读取历史对象前业务层应拒绝缺失的实例编码，避免误用新默认值。
- 旧版远端 PutObject/GetObject 继续接收完整对象键。新 Driver 接收相对键并添加一次根前缀。Local 写入使用同目录临时文件，校验长度后原子替换。旧 HTTP 上传保留 200 MiB 上限。
- 远端驱动对可定位的输入直接交给 SDK。不可回绕的输入先以有限内存写入系统临时文件，供 SDK 签名和重试使用，调用结束关闭并删除。部署时预留并发上传所需的临时磁盘容量。
- 存储实例配置需确保 APP 之间的目录或对象前缀隔离。旧 HTTP 服务和后续 File 的受保护对象应使用独立存储空间。现阶段尚未实现对已有文件引用的配置变更拦截，待接入 t_file 时验证。

## 兼容验证

先用已有单实例配置验证旧版上传下载、对象路径、预签名、公共目录和管理员限制，再引入多实例。分别测试两个同类实例、切换默认值、未知实例、跨 APP 同名实例和第三方驱动。对大文件和中断请求验证内存占用、关闭读取流、失败回收和后台清理。通过后再逐步切换旧服务内部实现。
