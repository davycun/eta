---
name: eta-menu
description: 在前端项目中实现动态菜单、新页签链接、页面路由与按钮权限。用于对接 Eta 后端的 /menu/my_menu、/menu/list、/menu/create。
---

# 菜单、页面与功能点

按 alias 对照前端已有路由白名单，分类节点用于分组，功能节点用于页面操作。验证当前用户和管理员视图。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

菜单用 parent_id 组织层级，type 取 classify（分类）、page（页面）、function（功能点）或 blank（新页签）。api 数组记录关联的 HTTP 方法与路径，接口权限检查由服务端参与。

## 加载当前用户导航

`POST /menu/my_menu`

登录或切换部门后请求，读取 data 和 children。前端可用 alias 匹配本地路由表。

```js
await api("/menu/my_menu", {
  "with_tree": true
})
```

## 维护菜单树

`POST /menu/list`

管理页读取可维护的菜单，当前用户导航使用 my_menu。

```js
await api("/menu/list", {
  "with_tree": true,
  "filters": [
    {
      "column": "namespace",
      "operator": "=",
      "value": "demo"
    }
  ]
})
```

## 新增页面

`POST /menu/create`

保存页面与查询接口的关联。需要按钮级控制时可在其下增加 function 节点。

```js
await api("/menu/create", {
  "data": [
    {
      "namespace": "demo",
      "name": "巡检记录",
      "alias": "inspection",
      "type": "page",
      "parent_id": "MENU_ID",
      "order": 10,
      "api": [
        {
          "uri": "/data/inspection/query",
          "method": "POST"
        }
      ]
    }
  ]
})
```

## 新页签链接

管理端可用下列数据调用 `POST /menu/create`。

```json
{"data":[{"namespace":"demo","name":"报表中心","type":"blank","url":"/reports"}]}
```

保存后的类型为 `blank` 时必须有 HTTP(S) 完整地址或站内相对路径。更新时可沿用原地址。禁止协议相对地址、反斜杠和其他协议。链接不授予目标系统的访问权限，避免在地址中携带凭据。

加载时只渲染菜单。仅在点击 blank 节点时调用下面的函数，其他节点沿用现有路由逻辑。无效地址应提示管理员修正。

```js
function openBlankMenu(menu) {
  const raw = menu.url
  if (menu.type !== "blank" || typeof raw !== "string" || !raw ||
      raw !== raw.trim() || raw.startsWith("//") || /[\\\x00-\x1f\x7f]/.test(raw)) return false
  try {
    const url = new URL(raw, window.location.href)
    if (!["https:", "http:"].includes(url.protocol)) return false
    if (url.origin !== window.location.origin && !/^https?:\/\//i.test(raw)) return false
    window.open(url.href, "_blank", "noopener,noreferrer")
    return true
  } catch {
    return false
  }
}
```

## 联调要点

菜单维护、角色授权和前端路由映射分别配置。新页面未出现时依次核对 valid、父节点、角色授权及 alias 映射。
