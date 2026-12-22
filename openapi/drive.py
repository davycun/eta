"""Drive routes exposed by pkg/module/drive/http.go."""


def register(paths, schemas):
    string = dict(type="string", minLength=1)
    integer = dict(type="integer", format="int64", minimum=1)
    size = dict(integer, minimum=0)
    digest = dict(type="string", pattern="^[0-9a-fA-F]{64}$")
    binary = dict(type="string", format="binary")

    def model(**fields):
        return dict(type="object", properties=fields, required=list(fields), additionalProperties=False)

    def choices(*values):
        return dict(type="string", enum=list(values))

    def ref(name):
        return {"$ref": "#/components/schemas/" + name}

    def query(name, schema=string, required=True):
        return {"in": "query", "name": name, "required": required, "schema": schema}

    def post(route, summary, body, result, params=(), errors=()):
        media = "application/octet-stream" if params else "application/json"
        envelope = model(code=choices("200"), success=dict(type="boolean", enum=[True]), message=string)
        if result is not None:
            envelope["properties"]["result"] = result
            envelope["required"].append("result")
        responses = {"200": dict(description="成功", content={"application/json": dict(schema=envelope)})}
        for code in (400, 401, 403, 500, *errors):
            responses[str(code)] = dict(description=messages[code], content={"application/json": dict(schema=ref("Error"))})
        paths["/drive/" + route] = dict(post=dict(
            tags=["Drive"], operationId="drive_" + route.replace("/", "_"), summary=summary,
            parameters=list(params), requestBody=dict(required=True, content={media: dict(schema=body)}),
            responses=responses))

    messages = {400: "参数、内容或存储模式无效", 401: "需要登录", 403: "无权访问或资源不存在",
                404: "未找到当前用户在该目录的任务", 409: "分片、版本或非空目录冲突", 410: "任务过期",
                500: "操作失败", 503: "提交结果待确认"}
    common = dict(name=string, size=size)
    task = model(parent_id=string, task_id=string)
    parts = dict(**common, sha256=digest, task_id=string, part_size=integer, part_count=integer,
                 part_concurrency=integer, expires_at=dict(integer, description="Unix 毫秒"))
    schemas["DriveMultipart"] = model(mode=choices("multipart"), **parts)
    schemas["DriveMultipart"]["properties"]["received"] = dict(type="array", items=integer, uniqueItems=True)
    schemas["DriveCompleted"] = model(mode=choices("completed"), **parts, drive_id=string)
    pending, done = ref("DriveMultipart"), ref("DriveCompleted")
    parent = query("parent_id")
    post("upload/init", "检查秒传资格并选择上传方式", model(parent_id=string, **common, sha256=digest),
         dict(oneOf=[model(mode=choices("ordinary"), **common, sha256=digest),
                     model(mode=choices("reused"), **common, sha256=digest, drive_id=string), pending]),
         errors=(503,))
    post("upload", "普通上传并新建逻辑文件", binary,
         model(mode=choices("ordinary"), **common, drive_id=string),
         [parent, query("name"), query("sha256", dict(digest, pattern="^([0-9a-fA-F]{64})?$"), False)], (503,))
    post("upload/part", "上传单片", binary, model(part_number=integer),
         [parent, query("task_id"), query("part_number", integer)], (404, 409, 410, 503))
    post("upload/progress", "查询任务及已接收分片", task, dict(oneOf=[pending, done]), errors=(404, 410))
    post("upload/complete", "合并分片并返回逻辑文件", task, done, errors=(404, 409, 410, 503))
    access = model(id=string, purpose=choices("download", "preview"))
    access["properties"]["mode"] = dict(choices("", "proxy", "direct"), default="")
    post("access", "按 Drive 权限签发限时访问地址", access,
         model(url=string, mode=choices("proxy", "direct"), expires_at=dict(type="string", format="date-time")))

    copy = model(id=string, parent_id=string)
    copy["properties"]["name"] = dict(type="string")
    entry = model(id=string, name=string, type=dict(type="integer", enum=[2]),
                  updated_at=integer, inherit_auth=dict(type="boolean"))
    post("copy", "复制文件并继承目标目录权限", copy,
         model(parent_id=string, total=integer, data=dict(type="array", items=entry)))
    items = dict(type="array", minItems=1, items=model(id=string, updated_at=integer))
    filters = dict(type="array", minItems=1, items=dict(oneOf=[
        model(column=choices("parent_id", "name"), operator=choices("="), value=string),
        model(column=choices("type"), operator=choices("="), value=dict(type="integer", enum=[1, 2]))]))
    schemas["DriveFilters"] = dict(filters, maxItems=3, description="仅等值，每列一次，多项取交集")
    for route, body in [("delete", model(data=items)), ("delete_by_filters", model(filters=ref("DriveFilters")))]:
        body["properties"]["recursive"] = dict(type="boolean", default=False)
        post(route, "删除逻辑记录及直接授权，非空目录须显式递归", body, None, errors=(409,))

    def page(*types):
        row = model(id=string, name=string, type=dict(type="integer", enum=list(types)),
                    updated_at=integer, inherit_auth=dict(type="boolean"))
        result = model(total=size, data=dict(type="array", items=row))
        result["properties"]["parent_id"] = string
        return result

    schemas["DrivePage"] = page(1, 2)
    views = model(view=choices("personal", "team", "shared"))
    views["properties"]["parent_id"] = choices("")
    children = model(view=choices("children"), parent_id=string)
    for view in (views, children):
        view["properties"].update(keyword=dict(type="string"), page_num=dict(size, default=1),
                                  page_size=dict(size, maximum=200, default=20))
    post("query", "查询个人、团队、共享或目录子项", dict(oneOf=[views, children]), ref("DrivePage"))
    folder = model(name=string, type=dict(type="integer", enum=[1]))
    folder["properties"]["parent_id"] = dict(type="string", description="省略或空串仅用于管理员创建团队根")
    post("create", "新建目录", model(data=dict(type="array", items=folder, minItems=1, maxItems=1)), page(1))

    def patch(**required):
        fields = dict(name=string, parent_id=string, inherit_auth=dict(type="boolean"))
        return dict(type="object", properties=dict(**required, **fields), additionalProperties=False,
                    anyOf=[dict(required=[field]) for field in fields],
                    **({"required": list(required)} if required else {}))

    schemas["DrivePatch"] = patch()
    post("update", "按 ID 和版本更新", model(data=dict(type="array", minItems=1,
         items=patch(id=string, updated_at=integer))), None, errors=(409,))
    post("update_by_filters", "按条件更新", model(filters=ref("DriveFilters"), data=ref("DrivePatch")), None)
    subject = dict(id=string, to_table=choices("t_user", "t_role", "t_department"), to_id=string)
    post("grant", "替换直接授权", model(**subject, auth_type=dict(type="integer", minimum=1, maximum=31)), None)
    post("revoke", "撤销直接授权", model(**subject), None)
