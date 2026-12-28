# 菜单、页面与功能点

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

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

升级时先在各 APP 库执行框架统一迁移，新增可空的 `url` 列，旧菜单无需回填。管理端可用下列数据调用 `POST /menu/create`。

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

## 源码入口

[menu/entity.go](../../../pkg/module/menu/entity.go) · [menu_srv/init.go](../../../pkg/module/menu/menu_srv/init.go) · [menu_srv/service.go](../../../pkg/module/menu/menu_srv/service.go)
