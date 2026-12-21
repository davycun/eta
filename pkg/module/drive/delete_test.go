package drive_test

import (
	"testing"

	"github.com/davycun/eta/pkg/eta/constants"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/drive"
	"github.com/davycun/eta/pkg/module/optlog"
	"github.com/stretchr/testify/require"
)

func TestDeleteTree(t *testing.T) {
	c, db := setup(t)
	root := folder(t, db, "")
	parent := folder(t, db, root.ID)
	nested := folder(t, db, parent.ID)
	protected := logical(t, db, nested.ID, "private")
	sibling := logical(t, db, root.ID, "sibling")
	require.NoError(t, db.Model(&protected).Update("inherit_auth", false).Error)
	uid := c.GetContextUserId()
	grant(t, db, root.ID, uid, constants.TableUser, auth.Delete)
	versions := map[string]int64{parent.ID: parent.UpdatedAt, sibling.ID: sibling.UpdatedAt}
	require.ErrorIs(t, drive.Delete(c, versions, false), drive.ErrNotEmpty)
	require.ErrorIs(t, drive.Delete(c, versions, true), drive.ErrDenied)
	require.ErrorIs(t, drive.DeleteByFilters(c, drive.Selection{ParentID: root.ID}, true), drive.ErrDenied)
	require.ErrorIs(t, drive.Delete(c, map[string]int64{root.ID: root.UpdatedAt}, true), drive.ErrInvalid)
	ids := []string{root.ID, parent.ID, nested.ID, protected.ID, sibling.ID}
	count := func(want int64) {
		var n int64
		require.NoError(t, db.Model(&drive.Drive{}).Where("id IN ?", ids).Count(&n).Error)
		require.Equal(t, want, n)
	}
	count(5)
	grant(t, db, protected.ID, uid, constants.TableUser, auth.Delete)
	versions[nested.ID] = nested.UpdatedAt + 1
	require.ErrorIs(t, drive.Delete(c, versions, true), drive.ErrConflict)
	count(5)
	versions[nested.ID] = nested.UpdatedAt
	require.NoError(t, drive.Delete(c, versions, true))
	count(1)
	var grants []auth.Auth2Role
	require.NoError(t, db.Where("from_table = ? AND from_id IN ?", constants.TableDrive, ids).Find(&grants).Error)
	require.Len(t, grants, 1)
	require.Equal(t, root.ID, grants[0].FromId)
	require.ErrorIs(t, drive.Delete(c, versions, true), drive.ErrDenied)
}

func TestManagerCopyDeleteAudit(t *testing.T) {
	c, db := setup(t)
	c.SetContextIsManager(true)
	root := folder(t, db, "")
	sub := folder(t, db, root.ID)
	src := logical(t, db, sub.ID, "file")
	copied, err := drive.CopyFile(c, src.ID, sub.ID, "")
	require.NoError(t, err)
	require.ErrorIs(t, drive.Delete(c, map[string]int64{sub.ID: sub.UpdatedAt}, false), drive.ErrNotEmpty)
	require.NoError(t, drive.DeleteByFilters(c, drive.Selection{ParentID: root.ID}, true))
	var logs []optlog.OptLog
	require.NoError(t, db.Where("opt_user_id = ?", c.GetContextUserId()).Find(&logs).Error)
	var events []string
	for _, log := range logs {
		events = append(events, log.OptType+" "+log.RsStatus+" "+log.OptTarget)
	}
	require.ElementsMatch(t, []string{"drive.copy success " + src.ID, "drive.copy success " + sub.ID, "drive.copy success " + copied.ID,
		"drive.delete failure " + sub.ID, "drive.delete success " + sub.ID, "drive.delete success " + src.ID, "drive.delete success " + copied.ID}, events)
}
