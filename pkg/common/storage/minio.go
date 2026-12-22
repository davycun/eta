package storage

import (
	"context"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type minioStore struct {
	client *minio.Client
	bucket string
}

func newMinio(c Storage, u *url.URL) (remote, error) {
	client, err := minio.New(u.Host, &minio.Options{Creds: credentials.NewStaticV4(c.AccessKey, c.SecretKey, ""), Secure: u.Scheme == "https", Region: c.Region, BucketLookup: minio.BucketLookupPath})
	if err != nil {
		return nil, err
	}
	return &minioStore{client, c.Bucket}, nil
}
func minioErr(err error) error {
	switch minio.ToErrorResponse(err).Code {
	case "NoSuchKey", "NotFound":
		return fs.ErrNotExist
	}
	return err
}
func (m *minioStore) put(c context.Context, k string, r io.Reader, n int64) error {
	_, err := m.client.PutObject(c, m.bucket, k, r, n, minio.PutObjectOptions{DisableContentSha256: true})
	return err
}
func (m *minioStore) open(c context.Context, k string) (io.ReadCloser, error) {
	r, _, _, err := (minio.Core{Client: m.client}).GetObject(c, m.bucket, k, minio.GetObjectOptions{})
	return r, minioErr(err)
}
func (m *minioStore) stat(c context.Context, k string) (*ObjectInfo, error) {
	o, err := m.client.StatObject(c, m.bucket, k, minio.StatObjectOptions{})
	if err != nil {
		return nil, minioErr(err)
	}
	return &ObjectInfo{Size: o.Size, ContentType: o.ContentType}, nil
}
func (m *minioStore) remove(c context.Context, k string) error {
	return minioErr(m.client.RemoveObject(c, m.bucket, k, minio.RemoveObjectOptions{}))
}
func (m *minioStore) sign(c context.Context, k string, ttl time.Duration, put bool, typ string) (string, error) {
	var u *url.URL
	var err error
	if put {
		if typ != "" {
			u, err = m.client.PresignHeader(c, http.MethodPut, m.bucket, k, ttl, nil, http.Header{"Content-Type": []string{typ}})
		} else {
			u, err = m.client.PresignedPutObject(c, m.bucket, k, ttl)
		}
	} else {
		u, err = m.client.PresignedGetObject(c, m.bucket, k, ttl, nil)
	}
	if err != nil {
		return "", err
	}
	return u.String(), nil
}
func (m *minioStore) list(c context.Context, p string) ([]ListObjectsResult, error) {
	out := []ListObjectsResult{}
	ctx, cancel := context.WithCancel(c)
	defer cancel()
	for o := range m.client.ListObjects(ctx, m.bucket, minio.ListObjectsOptions{Prefix: p}) {
		if o.Err != nil {
			return nil, o.Err
		}
		name := strings.TrimPrefix(o.Key, p)
		if strings.HasSuffix(name, "/") {
			out = append(out, ListObjectsResult{Name: strings.TrimSuffix(name, "/"), IsDir: true})
		} else {
			out = append(out, ListObjectsResult{Name: name, Size: ctype.NewIntPrt(o.Size), LastModified: ctype.NewLocalTimePrt(o.LastModified)})
		}
	}
	return out, c.Err()
}
