package template

import (
	"github.com/davycun/eta/pkg/common/ctx"
)

const (
	templateContextKey = "templateContextKey" // 表配置
)

func GetContextTemplate(c *ctx.Context) *Template {
	var (
		u = &Template{}
	)
	value, exists := c.Get(templateContextKey)
	if exists {
		u = value.(*Template)
	}
	return u
}
func SetContextTemplate(c *ctx.Context, u *Template) {
	c.Set(templateContextKey, u)
}

const publicKey = "eta.template.publicSubmission"

func MarkPublicSubmission(c *ctx.Context, id string) { c.Set(publicKey, id) }
func IsPublicSubmission(c *ctx.Context, id string) bool {
	v, ok := c.Get(publicKey)
	return ok && id != "" && v == id
}

func HasPublicSubmission(c *ctx.Context) bool { return c.GetString(publicKey) != "" }
