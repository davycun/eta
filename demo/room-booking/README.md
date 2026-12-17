# Roomly · 会议室预约

纯静态前端，浏览器直接调用 Eta。部署时只需要将 [public/](public/) 的内容放到 Nginx 静态目录，不需要构建、Node.js 服务或 npm 依赖。Node.js 仅用于可选的开发测试和技能脚本。

## 在任意路径部署

假设站点入口是 `https://room.mydomain.com/statics/room-booking`，Eta 服务由 Nginx 代理到同域的 `/eta/`。

1. 将 `public/` 下的文件复制到服务器的 `/srv/www/statics/room-booking/`。**不要发布项目根目录**。
2. 在部署目录新增与 index.html 同级的 `config.js`，可复制 [config.example.js](public/config.example.js)。
3. 在已有 HTTPS 站点的 server 块引入 [nginx.example.conf](nginx.example.conf) 中的配置，修改真实上游地址。确保 Nginx 已加载 JS 的 MIME 类型配置。验证配置后重新加载。
4. 打开入口，检查浏览器网络请求。无尾斜杠的入口应先跳到同路径的目录 URL，随后请求 `/statics/room-booking/config.js`。未登录时进入 `/statics/room-booking/login.html`。

```js
window.ROOM_BOOKING_CONFIG = {
  baseurl: "",
  basepath: "/eta/",
  appId: ""
};
```

| 配置 | 约定 | 缺省值 |
| --- | --- | --- |
| baseurl | API 来源，仅协议、主机和端口，如 https://api.example.org | 当前页面的 location.origin |
| basepath | Eta 接口路径前缀，与静态目录无关 | / |
| appId | 需要指定应用时填写字符串 ID | 使用用户默认应用 |

入口与登录页都在业务脚本之前加载相对路径 `./config.js`。加载不到时可能看到一次 404，仍按默认值运行。字段独立回退，首尾斜杠会自动处理。部署人员更新配置后刷新页面即可，无需修改源码。

| 部署场景 | 实际登录请求 |
| --- | --- |
| 无配置 | `https://room.mydomain.com/oauth2/login` |
| 示例配置 | `https://room.mydomain.com/eta/oauth2/login` |
| baseurl 为 https://api.example.org，basepath 为 /dev | `https://api.example.org/dev/oauth2/login` |

如果使用无配置模式，需让同域根路径的 `/oauth2/` 和 `/data/` 转发给 Eta，示例配置中提供了对应写法。跨域访问时由 API 端允许前端来源、POST、OPTIONS 和 Content-Type、Authorization、X-App-Id 请求头。HTTPS 页面使用 HTTPS 接口。部署在其它子路径时，同步修改 Nginx 的入口和目录映射，保留尾斜杠跳转。

## 使用与权限

每位使用者用自己的 Eta 账号登录。首次登录后，在会议室目录添加房间，再从日程看板选择空闲时段。我的预约提供详情与取消入口。预约使用北京时间 08:00–20:00，最多提前 90 天。

- 静态资源公开可读。登录跳转只控制页面体验，必须由 Eta 验证用户身份及读写权限。普通用户应可读取所需日程、创建本人的预约和删除本人的预约。会议室维护权限单独分配，普通账号不应拥有模板管理权限。
- 用户会话保存在当前标签页的 sessionStorage，刷新时复用，退出或过期后清除。不要在同一来源托管不受信任的脚本。登录密码不持久化。
- config.js 是公开脚本，只放公开参数。不要放管理员账号、密码、固定令牌、私钥。生产环境使用 HTTPS。代理日志不要记录请求体或 Authorization。

## 初始化 Eta 表

新应用需要预先创建下列模板。前端运行时只访问业务接口，不执行建表。

| 定义 | 模板 code | 数据约束 |
| --- | --- | --- |
| [会议室](plans/rooms.json) | meeting_room | 名称唯一 |
| [预约时段](plans/bookings.json) | meeting_slot | room_id、day、slot 联合唯一 |

每场预约按 30 分钟拆分为多条占用记录，booking_key 标识同一场会议。一次批量写入，数据库约束防止并发重复占用。取消时使用当前记录的 id 和 updated_at。

在可信开发环境中，按 [eta-template](../../skills/eta-template/SKILL.md) 配置目标应用和建表账号。以下命令从 demo/room-booking 运行，使用 Node.js 22.9+。apply 会为缺失模板建表，执行前先确认目标。不要把开发环境文件复制到静态站点。

```sh
npm run eta -- discover room_booking
npm run eta -- apply plans/rooms.json
npm run eta -- apply plans/bookings.json
npm run eta -- verify rooms
npm run eta -- verify bookings
```

已登记的模板信息留在本机 .eta/tables/，公开仓库只包含 plans/ 下的通用定义。运行时映射见 [public/eta.js](public/eta.js)。

## 测试与发布检查

- `npm test` 在本地测试配置回退、登录协议、时段与预约逻辑，不连接真实环境。
- `tests/live.mjs` 是可选的真实写入测试。仅在获准的开发应用中设置 ETA_LIVE_TEST=yes、ETA_API_URL、ETA_APP_ID、ETA_USERNAME 和 ETA_PASSWORD 后运行。它创建临时会议室，测试重叠预约、取消和重订，最后尝试清理本轮数据。
- 发布前检查 Git 暂存内容。确认 .env 文件、.local/、.eta/、部署用 public/config.js、证书和日志没有提交。只向静态站点复制 public/ 下的发布文件。
