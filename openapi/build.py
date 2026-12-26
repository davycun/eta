"""Build the shared Eta operation reference, standalone Skill and OpenAPI."""
import argparse
import json
import re
import sys
from pathlib import Path

from openapi_spec_validator import validate

import drive
import custom_sql
import file_api

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("--check", action="store_true", help="validate without writing files")
args = parser.parse_args()

ROOT = Path(__file__).resolve().parents[1]
API = ROOT / 'doc/api'
outputs = {}
def dump(value):
    return json.dumps(value, indent=2, ensure_ascii=False)

def obj(fields, *required):
    schema = dict(type='object', properties=fields)
    if required:
        schema['required'] = list(required)
    return schema

def array(item):
    return dict(type='array', items=item)

def ref(name):
    return {'$ref': '#/components/schemas/' + name}

s = {'type':'string'}
n = {'type':'integer','format':'int64'}
b = {'type':'boolean'}
ops = ['=', '!=', '>', '>=', '<', '<=', 'in', 'not in', 'like', 'is', 'is not']
schemas = {
    'Filter': obj(dict(column=s, operator=dict(type='string',enum=ops), value={},
                       logical_operator=dict(type='string',enum=['and','or','AND','OR']),
                       filters=array(ref('Filter')), expr=ref('Expression'))),
    'Expression': obj(dict(expr=s,vars=array(obj(dict(type=dict(type='string',enum=['column','value']),value={}), 'type','value'))),'expr'),
    'BaseEntity': obj(dict(id=s,updated_at=n,created_at=s,creator_id=s,updater_id=s,remark=s)),
    'Dictionary': {'allOf':[ref('BaseEntity'),obj(dict(namespace=s,name=s,category=s,alias=s,code=s,parent_id=s,order=n))]},
    'TemplateField': obj(dict(name=s, title=s, type=s, comment=s, default=s, binding_tag=s,
                              gorm_tag=s, es_tag=s), 'name', 'title', 'type', 'comment'),
    'TemplateIndex': obj({'class':s, 'fields':array(s), 'type':s, 'option':s}),
    'TemplateTable': obj(dict(table_name=s, fields=array(ref('TemplateField')),
                              indexes=array(ref('TemplateIndex')), history=b, field_updater=b,
                              ra_db_fields=array(s)), 'fields'),
    'Template': {'allOf':[ref('BaseEntity'), obj(dict(namespace=s, code=s, title=s, alias=s,
                    type=dict(type='string', enum=['private','public'], default='private'),
                    status=dict(type='string', enum=['ready','disable']), table=ref('TemplateTable')))]},
    'Dynamic': {'allOf':[ref('BaseEntity'),{'type':'object','additionalProperties':True}]},
    'Error': obj(dict(code=s,message=s,success=b,full_message=s,result={})),
}
# Management examples must never send dictionary patches to a template.
inspection = dict(namespace="demo", code="inspection", title="设备巡检", status="ready",
                  table=dict(fields=[
                      dict(name="device_name", title="设备名称", type="string", comment="设备显示名称", binding_tag="required"),
                      dict(name="outcome", title="巡检结果", type="string", comment="巡检结果编码")]))


def inspection_body(op, management):
    version = dict(id="1001" if management else "2001", updated_at=1700000000000)
    group = "namespace" if management else "outcome"
    key, value = ("code", "inspection") if management else ("device_name", "二号泵")
    where = dict(filters=[dict(column=key, operator="=", value=value)])
    columns = ["id", "updated_at", key, group]
    if management:
        columns += ["status", "table"]
    row = inspection if management else dict(device_name=value, outcome="issue")
    patch = dict(inspection, title="巡检登记") if management else dict(outcome="ok")
    return {
        "create": dict(data=[row]),
        "update": dict(data=[dict(version, **patch)]),
        "update_by_filters": dict(where, data=patch),
        "delete": dict(data=[version]),
        "delete_by_filters": where,
        "query": dict(where, columns=columns, page_num=1, page_size=2, auto_count=True),
        "detail": dict(columns=columns),
        "count": where,
        "aggregate": dict(where, group_columns=[group], aggregate_columns=[
            dict(column="id", agg_func="count", alias="items")]),
        "partition": dict(where, columns=columns[:2]+[group], partition_columns=[
            dict(columns=[group], agg_column="id", agg_func="count", alias="items")]),
    }[op]


base = {'namespace':'doc_demo','category':'demo'}
rows = [dict(base,name='note',code='a'),dict(base,name='memo',code='b')]
ids = [dict(id=str(1001+i),updated_at=1700000000000) for i in range(2)]
filters = [dict(column='namespace',operator='=',value='doc_demo')]
page = dict(page_num=1,page_size=10)
affected = dict(rows_affected=1)
# title, permission, input, result, behaviour
actions = {
 'create':('新增记录','创建',dict(data=rows),dict(rows_affected=2,data=ids),'单条也用数组。每项遵循实体新增约束。重复提交可能新增重复记录或触发唯一约束，超时先按业务键回查。读取返回的 id 和 updated_at。'),
 'update':('按版本更新','编辑',dict(data=[dict(ids[0],name='edited')]),dict(affected,data=dict(success_data=[dict(ids[0],updated_at=1700000000100)],err_data=[])),'每项携带 id、最新 updated_at 和要修改的字段。逐项检查 success_data 与 err_data，不能只看 HTTP 状态。重试前读取新版本。显式写零值见[字段选择](columns.md)。'),
 'update_by_filters':('按条件更新','编辑',dict(filters=filters,data=dict(remark='checked')),dict(rows_affected=2),'data 是一个补丁对象。作用于全部匹配记录，不按页限制，也没有逐行版本检查。重放可能更新新匹配的行。'),
 'delete':('按版本删除','删除',dict(data=[ids[0]]),affected,'每项传 id 与查询所得 updated_at。删除前核实依赖和业务限制。重放时记录可能已经不存在，检查影响行数。'),
 'delete_by_filters':('按条件删除','删除',dict(filters=filters),affected,'示例假设前一步已删除一条记录。删除全部匹配项，不传 data。重新执行会重新计算匹配范围，禁止自动重试。'),
 'query':('分页查询','读取',dict(filters=filters,columns=['id','name','updated_at'],order_by=[dict(column='id',asc=True)],auto_count=True,**page),dict(page,total=2,data=[dict(i,name=r['name']) for i,r in zip(ids,rows)]),'不传条件时请求可见范围的第一页。返回项可能附加必要字段。列表刷新时保持稳定排序。更多场景见[综合示例](examples.md)。'),
 'detail':('按 ID 查看详情','读取',dict(columns=['id','name','updated_at']),dict(page,data=[dict(ids[0],name='note')]),'路径 id 是必填字符串，使用 encodeURIComponent 编码。服务端追加主键条件。按 result.data?.[0] 读取，处理空数组或缺失值。'),
 'count':('统计记录数','读取',dict(filters=filters),dict(page,total=2),'读取 result.total ?? 0。不要将 page_size 当作数量。写入前计数只反映当前快照，无法锁定后续写入范围。'),
 'aggregate':('分组聚合','读取',dict(filters=filters,group_columns=['category'],aggregate_columns=[dict(column='id',agg_func='count',alias='items')]),dict(page,data=[dict(category='demo',items=2)]),'先按 filters 选行，再分组，每组返回一行。having 在分组后筛选，如 [{"column":"id","agg_func":"count","operator":">","value":1}]。items 为示例别名。'),
 'partition':('窗口统计','读取',dict(filters=filters,columns=['id','category'],partition_columns=[dict(columns=['category'],agg_column='id',agg_func='count',alias='items')]),dict(page,data=[dict(i,category='demo',items=2) for i in ids]),'窗口保留每条明细，items 为该行所在分类的总量。与 aggregate 对照，两条同分类记录分别返回 2，不能将这两行的 items 再次相加。')
}
fields = {
 'single_transaction':(b,'布尔值，默认 false。开启后按同一事务处理，仍需核对逐行结果'),
 'filters':(array(ref('Filter')),'[Filter 数组](filters/readme.md)，默认不限制业务范围'),
 'columns':(array(s),'字段名数组。默认由实体决定，参见[列规则](columns.md)'),
 'exclude_columns':(array(s),'排除字段名数组'),
 'page_num':(dict(n,default=1),'整数，从 1 开始，默认 1'),
 'page_size':(dict(n,default=10),'整数，默认 10'),
 'order_by':(array(obj(dict(column=s,asc=b),'column')),'[排序数组](order-by.md)，每项含 column 与 asc'),
 'auto_count':(dict(b,default=False),'布尔值，默认 false，开启后同时计数'),
 'extra':({},'模块扩展参数，按模块约定'),
 'group_columns':(array(s),'分组字段名数组，不分组时省略'),
 'aggregate_columns':(array(obj(dict(column=s,agg_func=s,alias=s),'column','agg_func')),'数组，column 指定字段，agg_func 指定函数，alias 指定结果键'),
 'partition_columns':(array(obj(dict(columns=array(s),agg_column=s,agg_func=s,alias=s),'columns','agg_column','agg_func')),'数组，columns 为分区字段数组，agg_column 为统计列，agg_func 为函数，alias 为结果键'),
 'having':(array(obj(dict(column=s,agg_func=s,operator=s,value={}))), '分组条件数组，使用聚合列、函数、比较符和值'),
 'recursive_filters':(array(ref('Filter')),'[递归起点](recursive.md)，仅适用于层级实体'),
 'with_tree':(b,'布尔值，默认 false，参见[树结构](tree.md)'),
 'is_up':(b,'布尔值，默认向下，true 向上'),
 'tree_depth':(n,'递归深度，按模块限制'),
 'conflict':(obj(dict(columns=array(s),on_constraint=s,do_nothing=b,update_all=b,do_updates=array(s))),'对象，冲突处理见[请求约定](request.md)'),
}
paths = {}
index = []
for op,(title,permission,body,result,notes) in actions.items():
    slug = op.replace('_','-')
    route = op + ('/{id}' if op=='detail' else '')
    index.append(f'| [名称]({slug}.md) | `/{route}` | {permission} |'.replace('名称',title))
    keys = ['extra']
    if op=='update':
        keys.append('single_transaction')
    required = []
    data_desc = ''
    if op in ('create','update','delete','update_by_filters'):
        required.append('data')
        data_desc = {'create':'实体对象数组，包含实体必填字段','update':'对象数组，每项含 id、updated_at 和补丁','delete':'对象数组，每项含 id、updated_at','update_by_filters':'单个对象，包含目标字段'}[op]
    if op.endswith('_by_filters'):
        required.append('filters')
        notes += ' 先用同一组[条件](filters/readme.md)查询和计数。空条件或无效条件必须在客户端阻止提交。'
    if op not in ('create','update','delete','detail'):
        keys.append('filters')
    if op=='create':
        keys.append('conflict')
    if op in ('query','detail','partition','update','update_by_filters'):
        keys.append('columns')
    if op in ('query','detail'):
        keys.append('exclude_columns')
    if op in ('query','aggregate','partition'):
        keys.extend(['page_num','page_size','order_by','auto_count'])
    if op=='query':
        keys.extend(['recursive_filters','with_tree','is_up','tree_depth'])
    if op=='aggregate':
        keys += ['group_columns','aggregate_columns','having']
        required.append('aggregate_columns')
    if op=='partition':
        keys.append('partition_columns')
        required.append('partition_columns')
    lines = ['| data | 必填 | '+data_desc+' |'] if data_desc else []
    for k in keys:
        lines.append(f'| {k} | {"必填" if k in required else "可选"} | {fields[k][1]} |')
    sample = dict(code='200',success=True,message='ok',result=result)
    details = {'page_size':'整数，每页容量','page_num':'整数，当前页','rows_affected':'整数，实际影响行数','total':'整数，匹配总数，零值可能省略','data':{'create':'数组，新增记录的字符串 id 与毫秒版本 updated_at','update':'对象，success_data 为成功记录数组，err_data 为失败项，失败时可能缺少成功数组','aggregate':'数组，分组字段与聚合别名键值','partition':'数组，明细字段与窗口别名键值'}.get(op,'实体数组，字段见[公共字段](base-entity.md)与目标模块')}
    output = '\n'.join(f'| result.{k} | {details[k]} |' for k in result)
    url = route.replace('{id}','1001')
    text = f"""# {title}

[通用接口](readme.md) · [响应与错误](response.md) · [示例背景](examples.md)

`POST /{{base}}/{route}` · JSON · Authorization 必填 · 需要目标实体的{permission}权限及对应数据范围。无必需 Query 参数。用实体前缀替换 {{base}}，例如 dict 或 data/{{code}}。

{notes}

## 请求体

| 字段 | 要求 | 类型及语义 |
| --- | --- | --- |
{chr(10).join(lines)}

### 字典示例

`POST /dict/{url}`

```json
{dump(body)}
```

## 成功响应

示例只保留相关字段。ID 和版本为示意值。

```json
{dump(sample)}
```

| 字段 | 类型与含义 |
| --- | --- |
{output}

## 异常与重试

[认证失败示例及错误处理](error.md)。400 检查绑定与字段类型，401 重新登录，403 检查授权，服务异常先核对实际结果。{"只读操作可重试，数据可能发生变化。" if permission=="读取" else "不要盲目重放写入，先按业务键或 ID 回查。"}
"""
    outputs[API/(slug+'.md')] = text
    for prefix,entity in [('dict','Dictionary'),('template','Template'),('data/{code}','Dynamic')]:
        params = [dict(name=k,**{'in':'path'},required=True,schema=s) for k in ('code','id') if '{'+k+'}' in prefix+'/'+route]
        props = {k:fields[k][0] for k in keys}
        if 'filters' in required:
            props['filters'] = dict(props['filters'],minItems=1)
        if data_desc:
            item = ref(entity)
            if op in ('update','delete'):
                item = {'allOf':[item,obj(dict(id=s,updated_at=n),'id','updated_at')]}
            if op=='create' and entity=='Dictionary':
                item = {'allOf':[item,obj(dict(namespace=s),'namespace')]}
            if op=='create' and entity=='Template':
                item = {'allOf':[item,obj(dict(status=s,table=ref('TemplateTable')),'status','table')]}
            props['data'] = item if op=='update_by_filters' else dict(array(item),minItems=1)
        payload = {k:n for k in result if k!='data'}
        if 'data' in result:
            payload['data'] = obj(dict(success_data=array(ref('BaseEntity')),err_data=array({}))) if op=='update' else array({'type':'object'} if op in ('aggregate','partition') else ref(entity))
        envelope = obj(dict(code=s,success=b,message=s,result=obj(payload)))
        responses = {'200':dict(description='检查 code、success 及操作结果',content={'application/json':dict(schema=envelope)}),
                     'default':dict(description='请求失败',content={'application/json':dict(schema=ref('Error'))})}
        example = body if entity == 'Dictionary' else inspection_body(op, entity == 'Template')
        if entity == 'Dynamic':
            params[0]['example'] = 'inspection'
        if entity == 'Template' and (data_desc or op == 'delete_by_filters'):
            responses['200']['description'] += '。修改定义可能改变物理表结构，删除会重命名表。'
        paths['/'+prefix+'/'+route] = {'post':dict(summary=title,tags=[entity],operationId=entity+'_'+op,parameters=params,
            requestBody=dict(required=bool(required),content={'application/json':dict(schema=obj(props,*required),example=example)}),responses=responses)}

outputs[API/'readme.md'] = """# 通用 API 参考

[认证](authentication.md) · [请求](request.md) · [响应](response.md) · [错误处理](error.md) · [公共实体](base-entity.md)

从模块取得前缀、开放方法和字段约束，再选操作。所有默认路由使用 POST。静态示例前缀 /dict，动态前缀 /data/{code}，code 必须从当前 APP 的模板元数据取得。模板管理使用 /template。操作说明中的字典示例不可直接套用到字段不同的表。

| 功能 | 相对路径 | 业务权限 |
| --- | --- | --- |
""" + '\n'.join(index) + """
| [导入](import.md) | /import | 新增及本人文件 |
| [导出](export.md) | /export | 按查询条件异步生成 XLSX |

默认注册要求 DisableApi 为 false。EnableMethod、DisableMethod 非空时需核实版本和处理器，以实际注册路径和权限为准。模块专用路由独立定义，尤其不要把本契约套到 Drive。

[过滤条件](filters/readme.md) · [字段](columns.md) · [分页](pagination.md) · [排序](order-by.md) · [递归](recursive.md) · [树](tree.md) · [场景示例](examples.md)

示例基于默认关系库实现，实际返回字段可因实体、权限和回调变化。字典十项操作已用 PostgreSQL 测试，动态表须在目标 APP 验证。
"""
schemas['ImportTask'] = obj(dict(
    id=s, tbl=s, name=s, status=dict(type='string', enum=['处理中','已完成','失败']),
    total=n, processed_count=n, fail_count=n, fail_reason=array(obj(dict(row=n,reason=s),'row','reason'))
), 'id', 'status', 'total', 'processed_count', 'fail_count')
task_response = {
    '200': dict(description='在 result.data 查看任务进度和失败行', content={'application/json':dict(
        schema=obj(dict(code=s,success=b,message=s,result=obj(dict(data=ref('ImportTask'))))))}),
    'default': dict(description='请求失败',content={'application/json':dict(schema=ref('Error'))})
}
schemas['ExportTask'] = obj(dict(
    id=s, tbl=s, status=dict(type='string', enum=['处理中','合并中','已完成','失败']),
    total=n, processed_count=n, fail_reason=dict(type='object', nullable=True)
), 'id', 'status', 'total', 'processed_count')
schemas['ExportFilter'] = dict(obj(dict(
    column=s, operator=dict(type='string',enum=ops), value={},
    logical_operator=dict(type='string',enum=['and','or','AND','OR']),
    filters=array(ref('ExportFilter')))), additionalProperties=False)
schemas['ExportInput'] = dict(obj(dict(
    export_name=s, filters=array(ref('ExportFilter')),
    order_by=array(dict(obj(dict(column=s,asc=b),'column'),additionalProperties=False)),
    export_fields=array(dict(obj(dict(field=s,name=s),'field'),additionalProperties=False))
)),additionalProperties=False)
export_response = {
    '200': dict(description='保存 result.data.id，等待任务已完成后下载',content={'application/json':dict(
        schema=obj(dict(code=s,success=b,message=s,result=obj(dict(data=ref('ExportTask'))))))}),
    'default': task_response['default']
}
task_id = [dict(name='id',required=True,schema=s,**{'in':'path'})]
paths['/task/export/{id}'] = {'post':dict(summary='查询本人导出任务',tags=['Task'],
    operationId='Task_exportProgress',parameters=task_id,responses=export_response)}
paths['/task/export/{id}/download'] = {'post':dict(summary='校验权限并下载最终工作簿',tags=['Task'],
    operationId='Task_exportDownload',parameters=task_id,responses={
        '200':dict(description='XLSX 文件',content={'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet':
            dict(schema=dict(type='string',format='binary'))}),
        'default':task_response['default']})}
for prefix, entity in [('dict','Dictionary'),('template','Template'),('data/{code}','Dynamic'),('user','User')]:
    params = [{'name':'code','in':'path','required':True,'schema':s}] if entity=='Dynamic' else []
    paths['/'+prefix+'/export'] = {'post':dict(
        summary='按查询条件异步导出 XLSX',tags=[entity],operationId=entity+'_export',parameters=params,
        requestBody=dict(required=True,content={'application/json':dict(schema=ref('ExportInput'))}),
        responses=export_response)}
    paths['/'+prefix+'/import'] = {'post':dict(
        summary='校验表头并异步新增 XLSX 数据',tags=[entity],operationId=entity+'_import',parameters=params,
        requestBody=dict(required=True,content={'application/json':dict(
            schema=dict(obj(dict(file_id=dict(s,minLength=1), batch_size=dict(
                type='integer',minimum=1,maximum=10000,default=1000,
                description='单批行数上限，省略时优先采用实体配置。宽表可能自动缩小批量。'
            )),'file_id'),additionalProperties=False))}),
        responses=task_response)}
paths['/task/import/{id}'] = {'post':dict(summary='查询本人导入任务',tags=['Task'],operationId='Task_importProgress',
    parameters=[{'name':'id','in':'path','required':True,'schema':s}],responses=task_response)}
drive.register(paths, schemas)
custom_sql.register(paths, schemas)
submission = paths['/data/{code}/create']['post']
submission.update(
    security=[dict(Eta=[]), dict(PublicApp=[])],
    description='登录用户按模板 Read 和 Create 数据规则提交。ready 且 public 的模板也允许公开填写，免登录时须提供 X-App-Id。无效令牌返回 401。公开填写默认一次一条，仅返回影响行数。')
submission['responses'].update({
    '401': dict(description='缺少有效身份或公开提交的 APP'),
    '403': dict(description='操作未获授权或超过公开提交限制')})
security_schemes = dict(Eta={"type": "apiKey", "in": "header", "name": "Authorization"})
security_schemes['PublicApp'] = dict(type='apiKey', name='X-App-Id', **{'in':'header'},
    description='只定位公开模板所在 APP，不代表用户身份或读权限。')
file_api.register(paths, schemas, security_schemes)
outputs[ROOT/'openapi/openapi.json'] = dump(dict(
    openapi='3.0.3', info=dict(title='Eta · 字典、模板、动态数据、Drive 与 File', version='0.1.0'),
    paths=paths, security=[dict(Eta=[])], components=dict(schemas=schemas, securitySchemes=security_schemes)
))+'\n'
for p in API.rglob('*.md'):
    outputs.setdefault(p,p.read_text())
for p,body in list(outputs.items()):
    if API in p.parents:
        outputs[ROOT/'skills/eta-api/references'/p.relative_to(API)] = body
validate(json.loads(outputs[ROOT/'openapi/openapi.json']))

# Installed skills must work without the repository. Retain local references
# and replace links to source files outside the package with plain labels.
module_skills = {'file': 'eta-file', 'drive': 'eta-drive', 'template': 'eta-template', 'customsql': 'eta-sql'}
for module, skill in module_skills.items():
    src = ROOT / 'doc/modules' / module
    dest = ROOT / 'skills' / skill / 'references'
    pages = sorted(src.glob('*.md'))
    if not pages:
        sys.exit(f'Missing module documentation: {src}')
    for p in pages:
        if p.name in {'design.md', 'database.md'}:
            continue
        body = p.read_text()
        body = re.sub(r'\[([^]]+)\]\((?:design|database)\.md(?:#[^)]*)?\)', r'\1', body)
        if module == 'template':
            body = body.replace('../../../skills/eta-template/SKILL.md', '../SKILL.md')
        outputs[dest/p.name] = re.sub(r'\[([^]]+)\]\(\.\./(?!SKILL\.md\))[^)]+\)', r'\1', body)

for p,body in outputs.items():
    if p.suffix == '.md':
        for block in re.findall(r'```json\n(.*?)\n```', body, re.S):
            json.loads(block)
        for link in re.findall(r'\]\(([^)#]+)',body):
            if '://' not in link and (p.parent/link).resolve() not in outputs and not (p.parent/link).exists():
                sys.exit(f'{p}: missing {link}')
    if args.check:
        if not p.exists() or p.read_text()!=body:
            sys.exit('Out of date: '+str(p))
    elif not p.exists() or p.read_text() != body:
        p.parent.mkdir(exist_ok=True,parents=True)
        p.write_text(body)
print(f'Validated {sum(len(item) for item in paths.values())} OpenAPI operations and {len(outputs)-1} Markdown files.')
