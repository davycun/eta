package drive_test

import (
	"testing"

	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/drive"
	"github.com/stretchr/testify/require"
)

func TestCopyFilePermissions(t *testing.T) {
	c, db := setup(t)
	src, dst := folder(t, db, ""), folder(t, db, "")
	id, task := global.GenerateIDStr(), global.GenerateIDStr()
	off := false
	d := drive.Drive{Type: drive.File, Name: "合同.pdf", ParentID: src.ID, FileID: &id, UploadTaskID: &task, InheritAuth: &off}
	require.NoError(t, db.Create(&d).Error)
	uid := c.GetContextUserId()
	grant(t, db, d.ID, uid, constants.TableUser, auth.Read)
	grant(t, db, dst.ID, uid, constants.TableUser, auth.Create)
	_, err := drive.CopyFile(c, d.ID, dst.ID, "")
	require.ErrorIs(t, err, drive.ErrDenied)
	require.NoError(t, db.Model(&auth.Auth2Role{}).Where("from_id = ? AND to_id = ?", d.ID, uid).Update("auth_type", auth.UsageWithRead).Error)
	_, err = drive.CopyFile(c, d.ID, src.ID, "")
	require.ErrorIs(t, err, drive.ErrDenied)
	_, err = drive.CopyFile(c, src.ID, dst.ID, "")
	require.ErrorIs(t, err, drive.ErrDenied)
	for _, name := range []string{"合同.pdf", "合同 (2).pdf"} {
		result, e := drive.CopyFile(c, d.ID, dst.ID, "")
		require.NoError(t, e)
		require.Equal(t, name, result.Name)
		require.NotEqual(t, d.ID, result.ID)
		require.Equal(t, id, *result.FileID)
		require.Nil(t, result.UploadTaskID)
		require.True(t, *result.InheritAuth)
		require.ErrorIs(t, drive.CheckFilePermission(c, []string{result.ID}), drive.ErrDenied)
	}
}
