package file

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestUnavailableRedis(t *testing.T) {
	closed := redis.NewClient(&redis.Options{MaxRetries: -1})
	require.NoError(t, closed.Close())
	for name, client := range map[string]*redis.Client{"missing": nil, "closed": closed} {
		t.Run(name, func(t *testing.T) {
			a, err := proxyAccess(context.Background(), client, grant{"app", "file", Download}, "", time.Minute)
			require.Error(t, err)
			require.Empty(t, a.URL)
			router := gin.New()
			router.Use(CaptureGrant)
			for _, method := range []string{http.MethodGet, http.MethodHead} {
				router.Handle(method, ContentPath, func(c *gin.Context) { serveContent(c, client) })
				r := httptest.NewRequest(method, ContentPath+"?token=test", nil)
				r.Header.Set("Authorization", "ignored")
				w := httptest.NewRecorder()
				router.ServeHTTP(w, r)
				require.Equal(t, http.StatusUnauthorized, w.Code)
				require.Empty(t, w.Body.Bytes())
			}
		})
	}
}
