# 传输加密接口

[文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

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

## 源码入口

[security_srv/controller.go](../../../pkg/module/security/security_srv/controller.go) · [constants/header.go](../../../pkg/eta/constants/header.go) · [plugin/plugin_crypt](../../../pkg/eta/plugin/plugin_crypt)
