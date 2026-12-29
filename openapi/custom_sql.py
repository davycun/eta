"""Eta SQL 工作台接口。"""


def register(paths, schemas):
    text = {"type": "string"}
    integer = {"type": "integer"}
    boolean = {"type": "boolean"}

    def obj(**fields):
        return {"type": "object", "properties": fields}

    def array(items):
        return {"type": "array", "items": items}

    def ref(key):
        return {"$ref": "#/components/schemas/SQL" + key}

    def content(schema):
        return {"application/json": {"schema": schema}}

    base = dict(id=text, code=text, name=text, parent=text)
    page = dict(page_size=integer, page_num=integer, count=boolean)
    definition = dict(sql=text, required=array(text), columns=array(text),
                      cache_ttl=dict(type="integer", minimum=0, maximum=86400))
    fields = dict(**base, **page, **definition, params={"type": "object"},
                  note=text, version=integer, actor=text, since=dict(type="string", format="date-time"), status=text)
    schemas["SQLDefinition"] = obj(**definition)
    schemas["SQLItem"] = obj(**base, creator_id=text, updated_at=integer, version=integer)
    schemas["SQLFolder"] = obj(id=text, name=text, parent=text, creator_id=text, updated_at=integer)
    schemas["SQLResult"] = obj(**page, rows=array(array({})), columns=array(text), total=integer)
    schemas["SQLVersion"] = obj(id=text, version=integer, definition=ref("Definition"),
                                created_at=text, creator_id=text, query_id=text, note=text, source=integer)
    schemas["SQLLog"] = obj(id=text, query_id=text, code=text, creator_id=text, status=text,
                            action=text, version=integer, ms=integer, rows=integer, hit=boolean, created_at=text)
    schemas["SQLError"] = obj(code=text, success=boolean, message=text)
    ops = {
        "query": ("即时只读查询", "sql params page_num page_size count", "sql", ref("Result")),
        "execute": ("执行发布版", "id code params page_num page_size count", "", ref("Result")),
        "debug": ("调试草稿", "id code params page_num page_size count", "", ref("Result")),
        "tables": ("查看模板物理表", "", "", array(obj(name=text, title=text, fields=array(obj(name=text, type=text, title=text))))),
        "save": ("保存草稿", "id code name parent sql required columns cache_ttl", "code name sql", ref("Item")),
        "delete": ("删除查询及版本", "id", "id", {"type": "object", "nullable": True}),
        "list": ("查询目录和定义摘要", "", "", obj(queries=array(ref("Item")), folders=array(ref("Folder")))),
        "detail": ("读取草稿源码", "id code", "", {"allOf": [ref("Item"), obj(draft=ref("Definition"))]}),
        "history": ("读取发布快照", "id code", "", array(ref("Version"))),
        "publish": ("发布已保存的草稿", "id note", "id", ref("Item")),
        "rollback": ("从历史快照发布", "id note version", "id version", ref("Item")),
        "folder": ("新建或编辑目录", "id name parent", "name", ref("Folder")),
        "remove_folder": ("删除空目录", "id", "id", {"type": "object", "nullable": True}),
        "logs": ("查询最近执行日志", "id actor since status", "", array(ref("Log"))),
        "export": ("提交 XLSX 导出", "id code sql params", "", obj(id=text)),
        "progress": ("查询导出进度", "id", "id", obj(id=text, status=text, total=integer)),
        "download": ("下载本人导出文件", "id", "id", None),
    }
    for op, (title, keys, required, data) in ops.items():
        body = obj(**{k: fields[k] for k in keys.split()})
        if required:
            body["required"] = required.split()
        if op in ("execute", "detail", "history", "debug", "export"):
            body["oneOf"] = [{"required": [k]} for k in (["id", "code", "sql"] if op == "export" else ["id", "code"])]
        success = content(obj(code=text, success=boolean, message=text, result=data)) if data else {
            "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": {
                "schema": {"type": "string", "format": "binary"}}}
        responses = {"200": {"description": title, "content": success}}
        for code in ("400", "401", "403", "429", "500"):
            responses[code] = {"description": "参数、登录、授权、资源或执行错误"}
            if code not in ("401", "403"):
                responses[code]["content"] = content(ref("Error"))
        paths["/sql/" + op] = {"post": dict(summary=title, tags=["CustomSQL"], operationId="SQL_" + op,
            description="Eta 内置 SQL 操作，使用 PostgreSQL，支持原生和 WASM 解析。", requestBody=dict(required=True, content=content(body)),
            responses=responses)}
