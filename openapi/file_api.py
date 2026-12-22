"""File's authenticated uploads and temporary-token content routes."""


def register(paths, schemas, security):
    def ref(name):
        return {"$ref": "#/components/schemas/" + name}

    def model(**props):
        return dict(type="object", properties=props, required=list(props), additionalProperties=False)

    def query(name, schema, required=True):
        return {"name": name, "in": "query", "required": required, "schema": schema}

    def mode(value):
        return dict(type="string", enum=[value])

    text = dict(type="string", minLength=1)
    positive = dict(type="integer", format="int64", minimum=1)
    digest = dict(type="string", pattern="^[a-fA-F0-9]{64}$")
    binary = {"application/octet-stream": dict(schema=dict(type="string", format="binary"))}
    meta = dict(name=text, size=dict(positive, minimum=0, maximum=2**63-2), sha256=digest)
    task = dict(**meta, task_id=text, part_size=positive, part_count=positive,
                part_concurrency=positive, expires_at=dict(positive, description="Unix 毫秒"))
    schemas["FileInit"] = model(**meta)
    schemas["FileTask"] = model(task_id=text)
    schemas["FileOrdinaryPlan"] = model(mode=mode("ordinary"), **meta)
    pending = model(mode=mode("multipart"), **task)
    pending["properties"]["received"] = dict(type="array", items=positive, uniqueItems=True, minItems=1)
    schemas["FileMultipartPlan"] = pending
    schemas["FileCompletedPlan"] = model(mode=mode("completed"), file_id=text, **task)
    for value in ("ordinary", "reused", "completed"):
        schemas["File" + value.title()] = model(mode=mode(value), **meta, file_id=text,
                                                extension=dict(type="string"), mime_type=text)

    errors = {400: "检查请求字段、媒体类型、大小及摘要", 401: "需要登录", 404: "任务不存在或不属于当前用户及入口",
              409: "缺片或同片号内容冲突", 410: "任务已过期", 500: "服务端操作失败", 503: "提交结果待确认"}

    def upload(action, summary, result, body=None, params=(), extra=()):
        content = {"application/json": dict(schema=body)} if body else binary
        envelope = model(code=mode("200"), success=dict(type="boolean", enum=[True]), message=mode("ok"), result=result)
        responses = {"200": dict(description="成功", content={"application/json": dict(schema=envelope)})}
        for code in (400, 401, 500, *extra):
            responses[str(code)] = dict(description=errors[code], content={"application/json": dict(schema=ref("Error"))})
        paths["/file/upload" + action] = dict(post=dict(
            tags=["File"], operationId="file_upload" + action.replace("/", "_"), summary=summary,
            parameters=list(params), requestBody=dict(required=True, content=content), responses=responses))

    upload("", "上传完整文件，要求已知 Content-Length", ref("FileOrdinary"),
           params=[query("name", text), query("sha256", dict(digest, pattern="^([a-fA-F0-9]{64})?$"), False)],
           extra=(503,))
    upload("/init", "检查秒传资格并选择上传方式", dict(oneOf=[
        ref("FileOrdinaryPlan"), ref("FileMultipartPlan"), ref("FileReused")]), ref("FileInit"))
    upload("/part", "上传单片", model(part_number=positive),
           params=[query("task_id", text), query("part_number", positive)], extra=(404, 409, 410, 503))
    upload("/progress", "查询任务进度", dict(oneOf=[ref("FileMultipartPlan"), ref("FileCompletedPlan")]),
           ref("FileTask"), extra=(404, 410))
    upload("/complete", "合并分片", ref("FileCompleted"), ref("FileTask"), extra=(404, 409, 410, 503))

    security["FileToken"] = {"type": "apiKey", "in": "query", "name": "token",
                             "description": "由业务授权接口签发，只传一次，有效期内可复用"}
    headers = {name: dict(schema=text) for name in ("Content-Disposition", "Cache-Control", "Referrer-Policy",
                                                    "X-Content-Type-Options", "Accept-Ranges")}
    headers["Content-Length"] = dict(schema=dict(positive, minimum=0))
    content = paths["/file/content"] = {}
    for method in ("get", "head"):
        responses = {str(code): dict(description=msg) for code, msg in {
            401: "临时授权无效或不可用", 403: "APP 不可用", 404: "文件无法打开",
            416: "范围不可满足", 503: "APP 数据库不可用"}.items()}
        for code, title in (("200", "完整文件"), ("206", "可定位流的部分内容")):
            response = dict(description=title, headers=headers.copy())
            if code == "206":
                response["headers"]["Content-Range"] = dict(schema=text)
            if method == "get":
                response["content"] = binary
            responses[code] = response
        content[method] = dict(tags=["File"], operationId="file_content_" + method,
                               summary="读取文件内容" if method == "get" else "读取响应头",
                               security=[dict(FileToken=[])], responses=responses,
                               parameters=[{"in": "header", "name": "Range", "required": False, "schema": text,
                                            "description": "仅可定位流支持，查询完整长度时省略"}])
