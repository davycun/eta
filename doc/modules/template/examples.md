# 动态模板设计

[模块首页](readme.md) · [文档首页](../../readme.md) · [前端接入](../../client.md) · [通用接口](../../api.md)

## 工作原理

模板相当于表单定义。创建回调校验字段名、补齐编码与表名，再处理建表、索引和触发器。code 在模板表上有唯一索引，省略物理表名时默认使用 d_ 加编码。以下示例需要开发应用中的建表权限。

## 查询是否已有巡检模板

`POST /template/query`

存在时先核对字段，已有同名模板不能重复创建。前端可按 table.fields[].title 渲染标签、按 name 生成提交键。

```js
await api("/template/query", {
  "filters": [
    {
      "column": "code",
      "operator": "=",
      "value": "inspection"
    }
  ],
  "columns": [
    "id",
    "code",
    "title",
    "status",
    "table"
  ]
})
```

## 创建两字段表单

`POST /template/create`

每个字段都需要 name、title、type 和 comment。类型使用 ctype 注册名，字段名建议用下划线和小写字母。status 支持 ready 和 disable。

```js
await api("/template/create", {
  "data": [
    {
      "namespace": "demo",
      "code": "inspection",
      "title": "设备巡检",
      "status": "ready",
      "table": {
        "fields": [
          {
            "name": "device_name",
            "title": "设备名称",
            "type": "string",
            "comment": "设备显示名称",
            "binding_tag": "required"
          },
          {
            "name": "outcome",
            "title": "巡检结果",
            "type": "string",
            "comment": "对应巡检结果字典编码"
          }
        ]
      }
    }
  ]
})
```

## 找到可用表单

`POST /template/query`

用户选中巡检表单后，使用 code 拼接 /data/inspection/query。

```js
await api("/template/query", {
  "filters": [
    {
      "column": "namespace",
      "operator": "=",
      "value": "demo"
    },
    {
      "column": "status",
      "operator": "=",
      "value": "ready"
    }
  ],
  "columns": [
    "code",
    "title",
    "alias"
  ]
})
```

## 联调要点

改变已有字段可能引发表结构变更。先在独立应用验证旧数据与前端表单兼容性，再发布变更。下一步是[写入巡检数据](../data/readme.md)。

## 源码入口

[template/entity.go](../../../pkg/module/template/entity.go) · [template_srv/service_callbacks_create.go](../../../pkg/module/template/template_srv/service_callbacks_create.go) · [entity/table.go](../../../pkg/core/entity/table.go) · [ctype/ctype.go](../../../pkg/common/dorm/ctype/ctype.go)
