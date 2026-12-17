---
name: eta-user
description: 在前端项目中实现个人资料、通讯录、切换部门与改密。用于对接 Eta 后端的 /user/current、/user/list、/user/set_current_dept。
---

# 用户与个人中心

列表关联参数放在 extra，当前部门放在 URL。账号操作反馈成功后刷新当前用户，清空敏感表单。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

用户基础信息属于本地库。用户列表通过专用 SQL 构建器查询，部门和角色属于关联信息，使用 extra 指定是否加载。个人中心接口根据当前会话定位用户。

## 个人资料

`POST /user/current`

读取 result.data 作为个人中心模型。修改资料、切换部门后重新获取。

```js
await api("/user/current", {})
```

## 通讯录分页

`POST /user/list`

读取 data 数组中的 user2dept 和 user2role。仅做用户选择器时可以省略这两个开关。按关联条件筛选可在 extra 中传 dept_filters、user2dept_filters 或 user2role_filters。

```js
await api("/user/list", {
  "page_num": 1,
  "page_size": 20,
  "auto_count": true,
  "extra": {
    "with_dept": true,
    "with_role": true
  }
})
```

## 切换当前部门

`POST /user/set_current_dept`

current_dept 是 URL 参数，取自用户所属部门。切换成功后重新请求菜单和依赖部门的数据。

```js
await api("/user/set_current_dept?current_dept=" + encodeURIComponent(deptId))
const current = await api("/user/current")
```

## 修改密码

`POST /user/change_passwd`

提交当前密码和新密码，成功后清空表单。修改手机号走 POST /user/change_phone，字段是 new_phone 与 code。

```js
await api("/user/change_passwd", { current_password: oldPassword, new_password: newPassword })
```

## 联调要点

账号字段在用户实体中叫 account，在登录接口中叫 username。后台重置接口 /user/reset_password 接受 user_id_list 和 new_password，个人改密页使用 change_passwd。
