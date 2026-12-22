package storage

import (
	"context"
	"errors"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
	"github.com/davycun/eta/pkg/common/dorm/ctype"
	"io"
	"io/fs"
	"net/url"
	"strings"
	"time"
)

type ossStore struct {
	client *oss.Client
	bucket string
}

func newOSS(c Storage, u *url.URL) (remote, error) {
	if c.Region == "" {
		host := strings.Split(u.Hostname(), ".")[0]
		if !strings.HasPrefix(host, "oss-") {
			return nil, ErrInvalidConfig
		}
		c.Region = strings.TrimSuffix(strings.TrimPrefix(host, "oss-"), "-internal")
	}
	cfg := oss.LoadDefaultConfig().WithRegion(c.Region).WithEndpoint(c.Endpoint).WithCredentialsProvider(credentials.NewStaticCredentialsProvider(c.AccessKey, c.SecretKey))
	return &ossStore{oss.NewClient(cfg), c.Bucket}, nil
}
func ossErr(err error) error {
	var e *oss.ServiceError
	if errors.As(err, &e) && (e.Code == "NoSuchKey" || e.StatusCode == 404 && e.Code != "NoSuchBucket") {
		return fs.ErrNotExist
	}
	return err
}
func (m *ossStore) put(c context.Context, k string, r io.Reader, n int64) error {
	_, err := m.client.PutObject(c, &oss.PutObjectRequest{Bucket: &m.bucket, Key: &k, Body: r, ContentLength: &n})
	return err
}
func (m *ossStore) open(c context.Context, k string) (io.ReadCloser, error) {
	o, err := m.client.GetObject(c, &oss.GetObjectRequest{Bucket: &m.bucket, Key: &k})
	if err != nil {
		return nil, ossErr(err)
	}
	return o.Body, nil
}
func (m *ossStore) stat(c context.Context, k string) (*ObjectInfo, error) {
	o, err := m.client.HeadObject(c, &oss.HeadObjectRequest{Bucket: &m.bucket, Key: &k})
	if err != nil {
		return nil, ossErr(err)
	}
	return &ObjectInfo{Size: o.ContentLength, ContentType: oss.ToString(o.ContentType)}, nil
}
func (m *ossStore) remove(c context.Context, k string) error {
	_, err := m.client.DeleteObject(c, &oss.DeleteObjectRequest{Bucket: &m.bucket, Key: &k})
	return ossErr(err)
}
func (m *ossStore) sign(c context.Context, k string, ttl time.Duration, put bool, typ string) (string, error) {
	var r any = &oss.GetObjectRequest{Bucket: &m.bucket, Key: &k}
	if put {
		req := &oss.PutObjectRequest{Bucket: &m.bucket, Key: &k}
		if typ != "" {
			req.ContentType = &typ
		}
		r = req
	}
	v, err := m.client.Presign(c, r, func(o *oss.PresignOptions) { o.Expires = ttl })
	if err != nil {
		return "", err
	}
	return v.URL, nil
}
func (m *ossStore) list(c context.Context, p string) ([]ListObjectsResult, error) {
	out := []ListObjectsResult{}
	req := &oss.ListObjectsV2Request{Bucket: &m.bucket, Prefix: &p, Delimiter: oss.Ptr("/")}
	for {
		v, err := m.client.ListObjectsV2(c, req)
		if err != nil {
			return nil, err
		}
		for _, o := range v.CommonPrefixes {
			out = append(out, ListObjectsResult{Name: strings.TrimSuffix(strings.TrimPrefix(oss.ToString(o.Prefix), p), "/"), IsDir: true})
		}
		for _, o := range v.Contents {
			item := ListObjectsResult{Name: strings.TrimPrefix(oss.ToString(o.Key), p), Size: ctype.NewIntPrt(o.Size)}
			if o.LastModified != nil {
				item.LastModified = ctype.NewLocalTimePrt(*o.LastModified)
			}
			out = append(out, item)
		}
		if !v.IsTruncated {
			return out, nil
		}
		req.ContinuationToken = v.NextContinuationToken
	}
}
