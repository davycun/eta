package file_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/davycun/eta/pkg/module/setting"
	"github.com/stretchr/testify/require"
)

const scope = "drive:test-folder"

func uploadRequest(body string) file.UploadRequest {
	return file.UploadRequest{Target: scope, Name: "sample.txt", Size: int64(len(body)), SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(body)))}
}
func newTask(t *testing.T, c *ctx.Context, body string) file.UploadPlan {
	t.Helper()
	p, err := file.InitUpload(c, uploadRequest(body))
	require.NoError(t, err)
	require.Equal(t, "multipart", p.Mode)
	require.NotEmpty(t, p.TaskID)
	return p
}

func TestUploadPlan(t *testing.T) {
	c, _ := setup(t)
	req := uploadRequest("a")
	req.Size = 50 << 20
	p, err := file.InitUpload(c, req)
	require.NoError(t, err)
	require.Equal(t, "ordinary", p.Mode)
	req.Size = 62 << 20
	p, err = file.InitUpload(c, req)
	require.NoError(t, err)
	require.EqualValues(t, 13, p.PartCount)
	require.EqualValues(t, 5<<20, p.PartSize)
	require.Equal(t, 3, p.PartConcurrency)
	require.WithinDuration(t, time.Now().Add(24*time.Hour), time.UnixMilli(p.ExpiresAt), 3*time.Second)
	req.SHA256 = "bad"
	_, err = file.InitUpload(c, req)
	require.ErrorIs(t, err, file.ErrInvalidUpload)
}

func TestMultipart(t *testing.T) {
	c, root := setup(t)
	setConfig(file.Config{UploadThreshold: 5, PartSize: 10, PartConcurrency: 2, UploadTTLSeconds: 60})
	body := rand.Text()
	p := newTask(t, c, body)
	require.EqualValues(t, 3, p.PartCount)
	id := p.TaskID
	put := func(i int64, s string) error { return file.UploadPart(c, scope, id, i, strings.NewReader(s)) }
	require.ErrorIs(t, put(0, ""), file.ErrInvalidUpload)
	require.ErrorIs(t, put(4, ""), file.ErrInvalidUpload)
	require.ErrorIs(t, put(2, "short"), storage.ErrSizeMismatch)
	require.ErrorIs(t, put(3, body[19:]), storage.ErrSizeMismatch)
	time.Sleep(15 * time.Millisecond)
	require.NoError(t, put(3, body[20:]))
	_, err := file.CompleteUpload(c, scope, id)
	require.ErrorIs(t, err, file.ErrMissingParts)
	setConfig(file.Config{UploadThreshold: 1, PartSize: 1, PartConcurrency: 1, UploadTTLSeconds: 2})
	resumed, err := file.UploadProgress(c.Clone(), scope, id)
	require.NoError(t, err)
	require.Equal(t, []int64{3}, resumed.Received)
	require.EqualValues(t, 10, resumed.PartSize)
	require.Equal(t, 2, resumed.PartConcurrency)
	require.Greater(t, resumed.ExpiresAt, p.ExpiresAt)
	require.WithinDuration(t, time.Now().Add(time.Minute), time.UnixMilli(resumed.ExpiresAt), 3*time.Second)
	require.NoError(t, put(3, body[20:]))
	require.ErrorIs(t, put(3, strings.Repeat("!", len(body)-20)), file.ErrPartConflict)
	after, err := file.UploadProgress(c, scope, id)
	require.NoError(t, err)
	require.Equal(t, resumed.ExpiresAt, after.ExpiresAt)
	errs := make(chan error, 3)
	for _, i := range []int64{2, 1, 2} {
		go func() { errs <- put(i, body[(i-1)*10:i*10]) }()
	}
	for range 3 {
		require.NoError(t, <-errs)
	}
	progress, err := file.UploadProgress(c, scope, id)
	require.NoError(t, err)
	require.Equal(t, []int64{1, 2, 3}, progress.Received)
	type result struct {
		id  string
		err error
	}
	results := make(chan result, 3)
	for range 3 {
		go func() { v, e := file.CompleteUpload(c, scope, id); results <- result{v, e} }()
	}
	var final string
	for range 3 {
		r := <-results
		require.NoError(t, r.err)
		require.NotEmpty(t, r.id)
		if final == "" {
			final = r.id
		}
		require.Equal(t, final, r.id)
	}
	var recordCount int64
	require.NoError(t, c.GetAppGorm().Model(&file.UploadRecord{}).Where("file_id = ?", final).Count(&recordCount).Error)
	require.EqualValues(t, 1, recordCount)
	var f file.File
	require.NoError(t, c.GetAppGorm().Where("id = ?", final).Take(&f).Error)
	data, err := os.ReadFile(filepath.Join(root, f.StoragePath))
	require.NoError(t, err)
	require.Equal(t, body, string(data))
	parts, err := os.ReadDir(filepath.Join(root, "eta-part"))
	require.NoError(t, err)
	require.Empty(t, parts)
	require.ErrorIs(t, put(1, body[:10]), file.ErrInvalidUpload)
	req := uploadRequest(body)
	req.AuthorizedFileID = final
	reused, err := file.InitUpload(c, req)
	require.NoError(t, err)
	require.Equal(t, final, reused.FileID)
	require.Equal(t, "reused", reused.Mode)
	require.NoError(t, c.GetAppGorm().Model(&file.UploadRecord{}).Where("file_id = ?", final).Count(&recordCount).Error)
	require.EqualValues(t, 2, recordCount)
}

func TestExpiredUpload(t *testing.T) {
	c, root := setup(t)
	first := c
	c = secondApp(t, first)
	body := strings.Repeat(rand.Text(), 3)
	task := newTask(t, c, body)
	require.NoError(t, file.UploadPart(c, scope, task.TaskID, 1, strings.NewReader(body[:10])))
	_, foreignErr := file.UploadProgress(first, scope, task.TaskID)
	require.Error(t, foreignErr)
	stranger := c.Clone()
	stranger.SetContextUserId(global.GenerateIDStr())
	_, err := file.UploadProgress(stranger, scope, task.TaskID)
	require.Error(t, err)
	_, err = file.UploadProgress(c, "other", task.TaskID)
	require.Error(t, err)
	db := c.GetAppGorm()
	require.NoError(t, db.Model(&file.UploadTask{}).Where("id = ?", task.TaskID).UpdateColumn("expires_at", int64(1)).Error)
	_, err = file.UploadProgress(c, scope, task.TaskID)
	require.ErrorIs(t, err, file.ErrUploadExpired)
	require.ErrorIs(t, file.UploadPart(c, scope, task.TaskID, 1, strings.NewReader(body[:10])), file.ErrUploadExpired)
	_, err = file.CompleteUpload(c, scope, task.TaskID)
	require.ErrorIs(t, err, file.ErrUploadExpired)
	require.NoError(t, file.CleanupUploads(context.Background(), db, 5))
	entries, err := os.ReadDir(filepath.Join(root, "eta-part"))
	require.NoError(t, err)
	require.Empty(t, entries)
	var count int64
	require.NoError(t, db.Model(&file.UploadTask{}).Count(&count).Error)
	require.Zero(t, count)
}

func TestMultipartIntegrity(t *testing.T) {
	for _, mode := range []string{"digest", "type", "tampered", "dedup"} {
		t.Run(mode, func(t *testing.T) {
			c, root := setup(t)
			body := rand.Text()
			var existing string
			var err error
			if mode == "dedup" {
				existing, err = file.Upload(c, "other", int64(len(body)), "", strings.NewReader(body))
				require.NoError(t, err)
			}
			setConfig(file.Config{UploadThreshold: 1, PartSize: 100})
			req := uploadRequest(body)
			if mode == "digest" {
				req.SHA256 = strings.Repeat("0", 64)
			}
			p, err := file.InitUpload(c, req)
			require.NoError(t, err)
			require.NoError(t, file.UploadPart(c, scope, p.TaskID, 1, strings.NewReader(body)))
			if mode == "type" {
				setConfig(file.Config{AllowedTypes: []string{"image/png"}})
			}
			if mode == "tampered" {
				var task file.UploadTask
				require.NoError(t, c.GetAppGorm().Where("id = ?", p.TaskID).Take(&task).Error)
				require.NoError(t, os.WriteFile(filepath.Join(root, task.Parts[1].Key), bytes.Repeat([]byte("!"), len(body)), 0600))
			}
			id, err := file.CompleteUpload(c, scope, p.TaskID)
			if mode == "dedup" {
				require.NoError(t, err)
				require.Equal(t, existing, id)
			} else {
				require.Error(t, err)
				require.Empty(t, id)
				if mode != "type" {
					require.ErrorIs(t, err, file.ErrDigestMismatch)
					entries, e := os.ReadDir(filepath.Join(root, "eta-part"))
					require.NoError(t, e)
					require.Empty(t, entries)
				}
			}
			objects, e := filepath.Glob(filepath.Join(root, "eta-file", "*"))
			require.NoError(t, e)
			if mode == "dedup" {
				require.Len(t, objects, 1)
			} else {
				require.Empty(t, objects)
			}
		})
	}
}

func TestMultipartLarge(t *testing.T) {
	c, root := setup(t)
	seed := []byte(rand.Text())
	block := bytes.Repeat(seed, (5<<20)/len(seed)+1)[:5<<20]
	h := sha256.New()
	for range 12 {
		h.Write(block)
	}
	h.Write(block[:2<<20])
	digest := fmt.Sprintf("%x", h.Sum(nil))
	p, err := file.InitUpload(c, file.UploadRequest{Target: scope, Name: "large", Size: 62 << 20, SHA256: digest})
	require.NoError(t, err)
	require.EqualValues(t, 13, p.PartCount)
	for i := int64(1); i <= 8; i++ {
		require.NoError(t, file.UploadPart(c, scope, p.TaskID, i, bytes.NewReader(block)))
	}
	cfg, _ := setting.GetStorageConfig(c.GetAppGorm())
	original := cfg.DefaultCode
	cfg.DefaultCode = "missing"
	setting.AddDefaultStorageConfig(cfg)
	resumed, err := file.UploadProgress(c.Clone(), scope, p.TaskID)
	require.NoError(t, err)
	require.Len(t, resumed.Received, 8)
	for i := int64(13); i >= 9; i-- {
		data := block
		if i == 13 {
			data = block[:2<<20]
		}
		require.NoError(t, file.UploadPart(c, scope, p.TaskID, i, bytes.NewReader(data)))
	}
	id, err := file.CompleteUpload(c, scope, p.TaskID)
	require.NoError(t, err)
	var f file.File
	require.NoError(t, c.GetAppGorm().Where("id = ?", id).Take(&f).Error)
	require.Equal(t, original, f.StorageCode)
	require.Equal(t, digest, f.SHA256)
	reader, err := os.Open(filepath.Join(root, f.StoragePath))
	require.NoError(t, err)
	defer reader.Close()
	h.Reset()
	size, err := io.Copy(h, reader)
	require.NoError(t, err)
	require.EqualValues(t, 62<<20, size)
	require.Equal(t, digest, fmt.Sprintf("%x", h.Sum(nil)))
}

func TestPartDuringCleanup(t *testing.T) {
	first, root := setup(t)
	c := secondApp(t, first)
	body := strings.Repeat(rand.Text(), 3)
	p := newTask(t, c, body)
	r, w := io.Pipe()
	defer w.Close()
	defer r.Close()
	done := make(chan error, 1)
	go func() { done <- file.UploadPart(c, scope, p.TaskID, 1, r) }()
	_, err := w.Write([]byte(body[:5]))
	require.NoError(t, err)
	db := c.GetAppGorm()
	require.NoError(t, db.Model(&file.UploadTask{}).Where("id = ?", p.TaskID).UpdateColumn("expires_at", int64(1)).Error)
	var group sync.WaitGroup
	cleanup := make(chan error, 2)
	for range 2 {
		group.Go(func() { cleanup <- file.CleanupUploads(context.Background(), db, 10) })
	}
	group.Wait()
	for range 2 {
		require.NoError(t, <-cleanup)
	}
	_, err = w.Write([]byte(body[5:10]))
	require.NoError(t, err)
	require.NoError(t, w.Close())
	require.Error(t, <-done)
	entries, err := os.ReadDir(filepath.Join(root, "eta-part"))
	require.NoError(t, err)
	require.Empty(t, entries)
}

// A fresh test binary has no in-process context, task or storage cache.
// The only shared state here is PostgreSQL and the private temporary directory.
func TestResumeProcess(t *testing.T) {
	if id := os.Getenv("ETA_TEST_UPLOAD_ID"); id != "" {
		c := appContext(t)
		c.SetContextUserId(os.Getenv("ETA_TEST_UPLOAD_CREATOR"))
		code := os.Getenv("ETA_TEST_UPLOAD_CODE")
		raw, err := json.Marshal(storage.Storage{RootFolder: os.Getenv("ETA_TEST_UPLOAD_ROOT")})
		require.NoError(t, err)
		setting.AddDefaultStorageConfig(setting.StorageConfig{DefaultCode: code, Instances: map[string]storage.Instance{code: {Driver: "local", Config: raw}}})
		p, err := file.UploadProgress(c, scope, id)
		require.NoError(t, err)
		require.Equal(t, []int64{1}, p.Received)
		require.NoError(t, file.UploadPart(c, scope, id, 2, strings.NewReader(os.Getenv("ETA_TEST_UPLOAD_TAIL"))))
		_, err = file.CompleteUpload(c, scope, id)
		require.NoError(t, err)
		return
	}
	c, root := setup(t)
	setConfig(file.Config{UploadThreshold: 1, PartSize: 16})
	body := rand.Text()
	p := newTask(t, c, body)
	require.NoError(t, file.UploadPart(c, scope, p.TaskID, 1, strings.NewReader(body[:16])))
	cfg, _ := setting.GetStorageConfig(c.GetAppGorm())
	exe, err := os.Executable()
	require.NoError(t, err)
	cmd := exec.CommandContext(t.Context(), exe, "-test.run=^TestResumeProcess$", "-test.timeout=60s")
	cmd.Env = append(os.Environ(), "ETA_TEST_UPLOAD_ID="+p.TaskID, "ETA_TEST_UPLOAD_CREATOR="+c.GetContextUserId(), "ETA_TEST_UPLOAD_CODE="+cfg.DefaultCode, "ETA_TEST_UPLOAD_ROOT="+root, "ETA_TEST_UPLOAD_TAIL="+body[16:])
	require.NoError(t, cmd.Run())
	after, err := file.UploadProgress(c, scope, p.TaskID)
	require.NoError(t, err)
	require.Equal(t, "completed", after.Mode)
	require.NotEmpty(t, after.FileID)
}

func TestCompletedTaskExpiry(t *testing.T) {
	first, root := setup(t)
	c := secondApp(t, first)
	body := strings.Repeat(rand.Text(), 3)
	p := newTask(t, c, body)
	for i := int64(1); i <= p.PartCount; i++ {
		start := (i - 1) * p.PartSize
		end := min(start+p.PartSize, p.Size)
		require.NoError(t, file.UploadPart(c, scope, p.TaskID, i, strings.NewReader(body[start:end])))
	}
	id, err := file.CompleteUpload(c, scope, p.TaskID)
	require.NoError(t, err)
	db := c.GetAppGorm()
	require.NoError(t, db.Model(&file.UploadTask{}).Where("id = ?", p.TaskID).UpdateColumn("expires_at", int64(1)).Error)
	require.NoError(t, file.CleanupUploads(context.Background(), db, 5))
	_, err = file.UploadProgress(c, scope, p.TaskID)
	require.Error(t, err)
	require.NoError(t, file.CheckUploadPermission(c, []string{id}))
	var f file.File
	require.NoError(t, db.Where("id = ?", id).Take(&f).Error)
	data, err := os.ReadFile(filepath.Join(root, f.StoragePath))
	require.NoError(t, err)
	require.Equal(t, body, string(data))
}
