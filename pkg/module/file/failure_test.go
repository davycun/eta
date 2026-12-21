package file_test

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type interruptReader struct {
	cancel context.CancelFunc
	reads  int
}

func (r *interruptReader) Read(p []byte) (int, error) {
	r.reads++
	if r.reads == 1 {
		for i := range p {
			p[i] = 'x'
		}
		return len(p), nil
	}
	if r.cancel != nil {
		r.cancel()
		return 1, nil
	}
	return 0, io.ErrUnexpectedEOF
}

func TestInterruptedUpload(t *testing.T) {
	c, root := setup(t)
	for _, cancelled := range []bool{false, true} {
		rc, cancel := context.WithCancel(context.Background())
		t.Cleanup(cancel)
		reader := &interruptReader{}
		if cancelled {
			reader.cancel = cancel
		}
		g, _ := gin.CreateTestContext(httptest.NewRecorder())
		g.Request = httptest.NewRequestWithContext(rc, "POST", "/", nil)
		ctx.BindGinContext(c, g)
		id, err := file.Upload(c, "part.bin", 1<<20, "", reader)
		if cancelled {
			require.ErrorIs(t, err, context.Canceled)
		} else {
			require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		}
		require.Empty(t, id)
		require.GreaterOrEqual(t, reader.reads, 2)
		entries, err := os.ReadDir(filepath.Join(root, "eta-file"))
		require.NoError(t, err)
		require.Empty(t, entries)
	}
	var count int64
	require.NoError(t, c.GetAppGorm().Model(&file.File{}).Where("creator_id = ?", c.GetContextUserId()).Count(&count).Error)
	require.Zero(t, count)
}

// Only the test session wraps the SQL pool. Other requests keep using their
// normal connections, even when the simulated commit acknowledgement is lost.
type testPool struct {
	*sql.DB
	failure string
}

var errLostReply = errors.New("lost commit reply")

func (p testPool) BeginTx(c context.Context, opts *sql.TxOptions) (gorm.ConnPool, error) {
	if p.failure == "insert" {
		opts = &sql.TxOptions{ReadOnly: true}
	}
	tx, err := p.DB.BeginTx(c, opts)
	if err != nil {
		return nil, err
	}
	return &testTx{Tx: tx, failure: p.failure}, nil
}

type testTx struct {
	*sql.Tx
	failure string
}

func (tx *testTx) Commit() error {
	if tx.failure == "unknown" {
		if err := tx.Tx.Rollback(); err != nil {
			return err
		}
	} else if err := tx.Tx.Commit(); err != nil {
		return err
	}
	return errLostReply
}

func TestMetadataFailure(t *testing.T) {
	for _, failure := range []string{"insert", "committed", "unknown"} {
		t.Run(failure, func(t *testing.T) {
			c, root := setup(t)
			db := c.GetAppGorm()
			raw, err := db.DB()
			require.NoError(t, err)
			session := db.WithContext(context.Background())
			session.Statement.ConnPool = testPool{raw, failure}
			c = c.Clone()
			c.SetAppGorm(session)
			body := rand.Text()
			id, uploadErr := file.Upload(c, "file", int64(len(body)), "", strings.NewReader(body))
			var rows []file.File
			require.NoError(t, db.Where("creator_id = ?", c.GetContextUserId()).Find(&rows).Error)
			entries, err := os.ReadDir(filepath.Join(root, "eta-file"))
			require.NoError(t, err)
			switch failure {
			case "insert":
				require.Error(t, uploadErr)
				require.NotErrorIs(t, uploadErr, file.ErrCommitUncertain)
				require.Empty(t, id)
				require.Empty(t, rows)
				require.Empty(t, entries)
			case "committed":
				require.NoError(t, uploadErr)
				require.Len(t, rows, 1)
				require.Equal(t, rows[0].ID, id)
				require.Len(t, entries, 1)
				b, e := os.ReadFile(filepath.Join(root, rows[0].StoragePath))
				require.NoError(t, e)
				require.Equal(t, body, string(b))
			case "unknown":
				require.ErrorIs(t, uploadErr, errLostReply)
				require.ErrorIs(t, uploadErr, file.ErrCommitUncertain)
				require.Empty(t, id)
				require.Empty(t, rows)
				require.Len(t, entries, 1)
			}
		})
	}
}

// Simulate a registered provider which supports signing but fails at runtime.
type brokenSigner struct{ storage.Driver }

func (brokenSigner) PresignRead(context.Context, string, time.Duration) (string, error) {
	return "https://example.invalid/partial", errors.New("provider details")
}

var registerBrokenSigner = sync.OnceValue(func() error {
	return storage.Register("file_test_broken_signer", func(raw json.RawMessage) (storage.Driver, error) {
		d, err := (storage.Instance{Driver: "local", Config: raw}).NewDriver()
		return brokenSigner{d}, err
	})
})

func TestSigningFailure(t *testing.T) {
	c, _ := setup(t)
	require.NoError(t, registerBrokenSigner())
	cfg, _ := setting.GetStorageConfig(c.GetAppGorm())
	inst := cfg.Instances[cfg.DefaultCode]
	inst.Driver = "file_test_broken_signer"
	cfg.Instances[cfg.DefaultCode] = inst
	setting.AddDefaultStorageConfig(cfg)
	body := rand.Text()
	id, err := file.Upload(c, "test", int64(len(body)), "", strings.NewReader(body))
	require.NoError(t, err)
	for _, mode := range []file.Mode{file.Auto, file.Direct} {
		a, e := file.IssueAccessURL(c, id, file.Download, mode)
		require.Error(t, e)
		require.NotContains(t, e.Error(), "provider details")
		require.Empty(t, a.URL)
	}
}
