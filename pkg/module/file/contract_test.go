package file_test

import (
	"crypto/rand"
	"encoding/json"
	"strings"
	"testing"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/common/http_tes"
	"github.com/davycun/eta/pkg/core/migrate"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/drive"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/stretchr/testify/require"
)

// Test-only contract service. Resolve the reference from the authorized
// contract, never from a caller-supplied storage ID.
type contractFixture struct {
	app         string
	readers     map[string]map[string]bool
	attachments map[string]map[string]string
	sign        func(*ctx.Context, string, file.Purpose, file.Mode) (file.Access, error)
	calls       int
}

func (f *contractFixture) access(c *ctx.Context, request map[string]string, purpose file.Purpose) (file.Access, error) {
	if len(request) != 2 || c.GetContextAppId() != f.app || !f.readers[request["contract_id"]][c.GetContextUserId()] {
		return file.Access{}, drive.ErrDenied
	}
	ref := f.attachments[request["contract_id"]][request["attachment_id"]]
	if ref == "" {
		return file.Access{}, drive.ErrDenied
	}
	f.calls++
	return f.sign(c, ref, purpose, file.Proxy)
}

func TestContractAttachmentAccess(t *testing.T) {
	manager, _ := setup(t)
	manager.SetContextIsManager(true)
	db := manager.GetAppGorm()
	require.NoError(t, migrate.NewMigrator(db, manager).Migrate(&drive.Drive{}))
	first, tokenA := newDriveUser(t, manager)
	second, tokenB := newDriveUser(t, manager)
	identity := func(id string) *ctx.Context {
		c := manager.Clone()
		c.SetContextIsManager(false)
		c.SetContextUserId(id)
		return c
	}
	a, b := identity(first), identity(second)
	root := drive.Drive{Type: drive.Folder, Name: global.GenerateIDStr()}
	require.NoError(t, db.Create(&root).Error)
	t.Cleanup(func() {
		require.NoError(t, db.Where("from_table = ? AND to_id IN ?", constants.TableDrive, []string{first, second}).Delete(&auth.Auth2Role{}).Error)
		require.NoError(t, db.Where("id = ? OR parent_id = ?", root.ID, root.ID).Delete(&drive.Drive{}).Error)
	})
	require.NoError(t, drive.Grant(manager, root.ID, drive.Subject{Table: constants.TableUser, ID: first}, auth.Admin))
	body := rand.Text()
	w := http_tes.PerformRequest("POST", "/drive/upload?name=contract.txt&parent_id="+root.ID, map[string]string{"Authorization": tokenA, "Content-Type": "application/octet-stream"}, body)
	require.Equal(t, 200, w.Code)
	var uploaded struct{ Result driveResponse }
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &uploaded))
	id := uploaded.Result.DriveID
	require.NotEmpty(t, id)
	require.NoError(t, drive.CheckFilePermission(a, []string{id}))
	require.ErrorIs(t, drive.CheckFilePermission(b, []string{id}), drive.ErrDenied)
	physical, err := file.Upload(a, "contract.txt", int64(len(body)), "", strings.NewReader(body))
	require.NoError(t, err)
	require.NoError(t, file.CheckUploadPermission(a, []string{physical}))
	require.ErrorIs(t, file.CheckUploadPermission(b, []string{physical}), file.ErrUploadPermission)
	for _, token := range []string{tokenA, tokenB} {
		require.Equal(t, 401, http_tes.PerformRequest("GET", "/file/content?file_id="+physical+"&drive_id="+id, map[string]string{"Authorization": token}, nil).Code)
	}
	read := func(url string) {
		t.Helper()
		cleanupDriveToken(t, url)
		resp := http_tes.PerformRequest("GET", url, nil, nil)
		require.Equal(t, 200, resp.Code)
		require.Equal(t, body, resp.Body.String())
	}
	fromDrive := func(token string, purpose file.Purpose, status int) {
		t.Helper()
		w := http_tes.PerformRequest("POST", "/drive/access", map[string]string{"Authorization": token, "Content-Type": "application/json"}, map[string]string{"id": id, "purpose": string(purpose)})
		require.Equal(t, status, w.Code)
		var res struct{ Result driveResponse }
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
		if status == 200 {
			read(res.Result.URL)
		} else {
			require.Empty(t, res.Result.URL)
		}
	}
	readers := map[string]map[string]bool{"C1": {first: true, second: true}, "C2": {first: true}}
	fixtures := []*contractFixture{
		{app: a.GetContextAppId(), readers: readers, attachments: map[string]map[string]string{"C1": {"A1": id}, "C2": {"A2": id}}, sign: drive.IssueAccessURL},
		{app: a.GetContextAppId(), readers: readers, attachments: map[string]map[string]string{"C1": {"A1": physical}, "C2": {"A2": physical}}, sign: file.IssueAccessURL},
	}
	request := map[string]string{"contract_id": "C1", "attachment_id": "A1"}
	denied := func(f *contractFixture, c *ctx.Context, req map[string]string, purpose file.Purpose) {
		t.Helper()
		before := f.calls
		access, e := f.access(c, req, purpose)
		require.ErrorIs(t, e, drive.ErrDenied)
		require.Empty(t, access.URL)
		require.Equal(t, before, f.calls)
	}
	subject := drive.Subject{Table: constants.TableUser, ID: second}
	for _, purpose := range []file.Purpose{file.Download, file.Preview} {
		fromDrive(tokenA, purpose, 200)
		fromDrive(tokenB, purpose, 403)
		for _, f := range fixtures {
			for _, c := range []*ctx.Context{a, b} {
				access, e := f.access(c, request, purpose)
				require.NoError(t, e)
				read(access.URL)
			}
			denied(f, b, map[string]string{"contract_id": "C1", "attachment_id": "A2"}, purpose)
			denied(f, b, map[string]string{"contract_id": "C2", "attachment_id": "A2"}, purpose)
			for _, field := range []string{"drive_id", "file_id"} {
				denied(f, b, map[string]string{"contract_id": "C1", "attachment_id": "A1", field: "fake"}, purpose)
			}
		}
		fromDrive(tokenB, purpose, 403)
		require.NoError(t, drive.Grant(manager, id, subject, auth.UsageWithRead))
		delete(readers["C1"], second)
		fromDrive(tokenB, purpose, 200)
		for _, f := range fixtures {
			denied(f, b, request, purpose)
		}
		require.NoError(t, drive.Revoke(manager, id, subject))
		readers["C1"][second] = true
	}

	// Deleting the logical entry invalidates only the Drive reference.
	var src drive.Drive
	require.NoError(t, db.Where("id = ?", id).Take(&src).Error)
	copy, e := drive.CopyFile(a, id, root.ID, "")
	require.NoError(t, e)
	prior, e := fixtures[0].access(b, request, file.Download)
	require.NoError(t, e)
	require.NoError(t, drive.Delete(a, map[string]int64{id: src.UpdatedAt}, false))
	fromDrive(tokenA, file.Download, 403)
	require.ErrorIs(t, drive.CheckFilePermission(a, []string{id}), drive.ErrDenied)
	read(prior.URL)
	for _, purpose := range []file.Purpose{file.Download, file.Preview} {
		missing, e := fixtures[0].access(b, request, purpose)
		require.ErrorIs(t, e, drive.ErrDenied)
		require.Empty(t, missing.URL)
		direct, e := fixtures[1].access(b, request, purpose)
		require.NoError(t, e)
		read(direct.URL)
		independent, e := drive.IssueAccessURL(a, copy.ID, purpose, file.Proxy)
		require.NoError(t, e)
		read(independent.URL)
	}
}
