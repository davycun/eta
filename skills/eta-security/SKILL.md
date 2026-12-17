---
name: eta-security
description: 在前端项目中实现Eta 传输加密适配和公钥协商。用于对接 Eta 后端的 /security/public_key。
---

# 传输加密接口

确认部署协议、算法与现有加密适配器。仅返回公钥不能证明传输加密已启用，缺少协议时说明未接入部分。

优先复用项目的请求层、表单与状态管理。示例变量和 ID 由实际项目提供。区分生成代码和执行操作，只在目标环境与操作范围已获授权时发起真实写入。交付时说明验证结果和依赖的后端配置。

示例约定 api(path, body, method = "POST") 返回已解包的 result。普通请求发 JSON，Authorization 原样使用登录返回的 authorization。检查 HTTP 状态与 success 后再读结果。登录用 POST /oauth2/login 提交 username、password 和可选 app_id。部署启用传输加密时复用其协议客户端。

## 工作原理

传输加密由中间件处理。公钥接口按请求头 X-CRYPT-ASYMMETRIC-ALGO、查询参数 algo、默认算法的顺序选择公钥。传输协议与数据库字段加密是不同处理阶段。

## 获取默认公钥

`GET /security/public_key`

默认返回 sm2_pkcs8_c1c3c2。检查返回的算法标识与项目使用的客户端实现是否匹配。

```js
const { data } = await api("/security/public_key", undefined, "GET")
const { algo, public_key } = data
```

## 明确选择算法

`GET /security/public_key`

公钥接口也接受 POST。协商过程由应用统一的加密客户端处理，避免在业务组件重复实现。

```js
const keyInfo = await api("/security/public_key?algo=rsa_pkcs1_v1.5", undefined, "GET")
```

## 联调要点

启用传输加密的部署需要使用匹配的请求拦截器。POST /security/update_transfer_key 由会话加密组件负责调用，普通 JSON 示例未实现该协议。
