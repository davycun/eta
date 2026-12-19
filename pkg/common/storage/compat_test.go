package storage_test

import (
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/storage"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestStorageLegacyLocal(t *testing.T) {
	root := t.TempDir()
	c := ctx.NewContext()
	svc := storage.NewStorageSvc(c, storage.Storage{Platform: "local", RootFolder: root + "/"})
	key := "public/docs/a.txt"
	require.NoError(t, svc.PutObject("/"+key, []byte("hello")))
	raw, err := os.ReadFile(filepath.Join(root, key))
	require.NoError(t, err)
	require.Equal(t, "hello", string(raw))
	data, err := svc.GetObject(key)
	require.NoError(t, err)
	require.Equal(t, raw, data)
	param := &storage.DeleteObjectsParam{Keys: []string{key}}
	_, err = svc.ListObjects("public")
	require.Error(t, err)
	_, err = svc.DeleteObjects(param)
	require.Error(t, err)
	c.SetContextIsManager(true)
	list, err := svc.ListObjects("public/docs")
	require.NoError(t, err)
	require.Len(t, *list, 1)
	require.Equal(t, "a.txt", (*list)[0].Name)
	results, err := svc.DeleteObjects(param)
	require.NoError(t, err)
	require.True(t, (*results)[0].Deleted)
	_, err = svc.GetObject(key)
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestStorageLegacyPresign(t *testing.T) {
	g, _ := gin.CreateTestContext(httptest.NewRecorder())
	g.Request = httptest.NewRequest("GET", "https://files.example.test/", nil)
	c := ctx.NewContextWithGinContext(g)
	c.SetContextAppId("123")
	c.SetContextUserId("456")
	svc := storage.NewStorageSvc(c, storage.Storage{Platform: "local", ForwardPath: "/eta", Https: true})
	for _, action := range []string{storage.Download, storage.Upload} {
		result := storage.PreSignedResult{}
		param := storage.PreSignedParam{FileName: "/public/docs/a.txt", Expires: 300, DisableAppendTime: true}
		require.NoError(t, svc.PreSignedUrl(action, &param, &result))
		u, err := url.Parse(result.PreSignedUrl)
		require.NoError(t, err)
		require.Equal(t, "/eta/storage/"+action+"/public/docs/a.txt", u.Path)
		require.Equal(t, "files.example.test", u.Host)
		g.Request = httptest.NewRequest("GET", u.String(), nil)
		app, user, err := storage.VerifyLocalPreSignedParam(g, "/"+result.FilePath)
		require.NoError(t, err)
		require.Equal(t, "123", app)
		require.Equal(t, "456", user)
	}
	object, relative := storage.NewObjectKey("docs/a.txt", "prefix", true)
	require.Regexp(t, "^prefix/docs/[0-9]+/a.txt$", object)
	require.Equal(t, "prefix/docs/"+relative, object)
}
