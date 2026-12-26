package constants

const (
	TemplateDataPrefix = "/data"
	// TemplateDataParam 是 Gin 路由参数名，与模板实体的 Code 字段独立。
	TemplateDataParam   = "code"
	TemplateDataBaseUrl = TemplateDataPrefix + "/:" + TemplateDataParam
)
