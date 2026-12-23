package file

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/core/service"
	"github.com/davycun/eta/pkg/module/app"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var ErrDirectUnsupported = errors.New("file: direct access unsupported")

type Mode string

const (
	Auto        Mode = ""
	Proxy       Mode = "proxy"
	Direct      Mode = "direct"
	ContentPath      = "/file/content"
)

type Purpose string

const (
	Download Purpose = "download"
	Preview  Purpose = "preview"
)

type Access struct {
	URL       string    `json:"url"`
	Mode      Mode      `json:"mode"`
	ExpiresAt time.Time `json:"expires_at"`
}

type grant struct {
	AppID   string
	FileID  string
	Purpose Purpose
}

func tokenKey(token string) string {
	return fmt.Sprintf("eta:file:read:%x", sha256.Sum256([]byte(token)))
}

func load(db *gorm.DB, id string) (File, storage.Driver, error) {
	var f File
	if err := db.Where("id = ?", id).Take(&f).Error; err != nil {
		return f, nil, err
	}
	if f.StorageCode == "" || f.StoragePath == "" {
		return f, nil, storage.ErrInvalidConfig
	}
	_, d, err := resolve(db, f.StorageCode)
	return f, d, err
}

// IssueAccessURL signs a physical file for an already authorized operation.
// The calling business endpoint checks the record and purpose. Resolve the ID
// from that record (possibly through Drive), never from an unverified request.
// The caller need not be the uploader or have access through another endpoint.
func IssueAccessURL(c *ctx.Context, id string, purpose Purpose, mode Mode) (Access, error) {
	cfg, err := config(c)
	if err != nil {
		return Access{}, err
	}
	if id == "" || purpose != Download && purpose != Preview || mode != Auto && mode != Direct && mode != Proxy {
		return Access{}, errors.New("file: invalid access request")
	}
	rc := requestContext(c)
	f, d, err := load(c.GetAppGorm(), id)
	if err != nil {
		return Access{}, err
	}
	signer, canSign := d.(storage.ReadPresigner)
	if mode == Direct && !canSign {
		return Access{}, ErrDirectUnsupported
	}
	direct := mode != Proxy && canSign
	seconds := cfg.AccessTokenTTLSeconds
	if direct {
		seconds = cfg.DirectTTLSeconds
	}
	if seconds == 0 {
		seconds = 300
	}
	if seconds < 1 || seconds > int64((1<<63-1)/time.Second) {
		return Access{}, errors.New("file: invalid TTL")
	}
	ttl := time.Duration(seconds) * time.Second
	if direct {
		result := Access{Mode: Direct, ExpiresAt: time.Now().Add(ttl)}
		result.URL, err = signer.PresignRead(rc, f.StoragePath, ttl)
		if err != nil || result.URL == "" {
			return Access{}, errors.New("file: signing failed")
		}
		return result, nil
	}
	base, err := url.Parse(cfg.PublicBaseURL)
	if err != nil || base.RawQuery != "" || base.Fragment != "" || base.User != nil || cfg.PublicBaseURL != "" && (base.Host == "" || base.Scheme != "http" && base.Scheme != "https") {
		return Access{}, errors.New("file: invalid public base URL")
	}
	return proxyAccess(rc, global.GetRedis(), grant{c.GetContextAppId(), id, purpose}, cfg.PublicBaseURL, ttl)
}

func proxyAccess(rc context.Context, client *redis.Client, g grant, base string, ttl time.Duration) (Access, error) {
	if client == nil {
		return Access{}, errors.New("file: Redis unavailable")
	}
	token := rand.Text()
	data, err := json.Marshal(g)
	if err != nil {
		return Access{}, err
	}
	expires := time.Now().Add(ttl)
	if err = client.Set(rc, tokenKey(token), data, ttl).Err(); err != nil {
		return Access{}, err
	}
	return Access{Mode: Proxy, URL: strings.TrimRight(base, "/") + ContentPath + "?token=" + token, ExpiresAt: expires}, nil
}

func InitModule() {
	service.RegisterImportSource(openImport)
	registerUploads(global.GetGin())
	global.GetGin().GET(ContentPath, content)
	global.GetGin().HEAD(ContentPath, content)
}

func IsContent(c *gin.Context) bool {
	return c.FullPath() == ContentPath && (c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead)
}

// CaptureGrant removes the bearer URL before logging and telemetry middleware.
// Keep only the hashed lookup key in the Gin context.
func CaptureGrant(c *gin.Context) {
	if !IsContent(c) {
		return
	}
	query, err := url.ParseQuery(c.Request.URL.RawQuery)
	c.Request.URL.RawQuery = ""
	c.Request.RequestURI = c.Request.URL.RequestURI()
	tokens := query["token"]
	if err == nil && len(tokens) == 1 && tokens[0] != "" {
		c.Set("eta.file.grant", tokenKey(tokens[0]))
	}
}

func content(c *gin.Context) {
	serveContent(c, global.GetRedis())
}

func serveContent(c *gin.Context, client *redis.Client) {
	c.Header("Cache-Control", "private, no-store")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("X-Content-Type-Options", "nosniff")
	rc := c.Request.Context()
	key := c.GetString("eta.file.grant")
	if client == nil || key == "" {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	raw, err := client.Get(rc, key).Bytes()
	var g grant
	if err != nil || json.Unmarshal(raw, &g) != nil || g.AppID == "" || g.FileID == "" || g.Purpose != Download && g.Purpose != Preview {
		c.AbortWithStatus(http.StatusUnauthorized)
		return
	}
	ap, err := app.LoadAppById(global.GetLocalGorm(), g.AppID)
	if err != nil || ap.ID != g.AppID {
		c.AbortWithStatus(http.StatusForbidden)
		return
	}
	db, err := global.LoadGormSetAppId(ap.ID, ap.GetDatabase())
	if err != nil || db == nil {
		c.AbortWithStatus(http.StatusServiceUnavailable)
		return
	}
	f, d, err := load(db, g.FileID)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	r, err := d.Open(rc, f.StoragePath)
	if err != nil {
		c.AbortWithStatus(http.StatusNotFound)
		return
	}
	defer r.Close()
	c.Header("Content-Disposition", "attachment")
	c.Header("Content-Type", "application/octet-stream")
	if seeker, ok := r.(io.ReadSeeker); ok {
		http.ServeContent(c.Writer, c.Request, "", time.Time{}, seeker)
		return
	}
	c.Header("Content-Length", fmt.Sprint(f.Size))
	if c.Request.Method == http.MethodGet {
		_, _ = io.Copy(c.Writer, r)
	}
}

func openImport(c *ctx.Context, id string) (io.ReadCloser, error) {
	if err := CheckUploadPermission(c, []string{id}); err != nil {
		return nil, err
	}
	f, d, err := load(c.GetAppGorm(), id)
	if err != nil {
		return nil, err
	}
	return d.Open(requestContext(c), f.StoragePath)
}
