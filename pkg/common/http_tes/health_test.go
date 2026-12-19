package http_tes_test

import (
	"net/http"
	"testing"

	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/stretchr/testify/require"
)

func TestHealthDependencies(t *testing.T) {
	var result struct {
		Message  string `json:"message"`
		Database struct {
			Health bool `json:"health"`
		} `json:"database"`
		Redis struct {
			Health bool `json:"health"`
		} `json:"redis"`
	}
	http_tes.Call(t, http_tes.HttpCase{
		Method:       http.MethodGet,
		Path:         "/health?middleware=database,redis",
		ResponseDest: &result,
	})
	require.Equal(t, "ok", result.Message)
	require.True(t, result.Database.Health)
	require.True(t, result.Redis.Health)
}
