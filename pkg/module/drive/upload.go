package drive

import (
	"errors"
	"strconv"
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/logger"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type uploadInit struct {
	Parent string `json:"parent_id"`
	Name   string `json:"name"`
	Size   *int64 `json:"size"`
	Digest string `json:"sha256"`
}
type uploadTask struct {
	Parent string `json:"parent_id"`
	Task   string `json:"task_id"`
}
type uploadResult struct {
	file.UploadPlan
	DriveID string `json:"drive_id,omitempty"`
}

const uploadAuditTarget = "eta.drive.upload.auditTarget"

// File owns the outer transaction. Record failed HTTP attempts only after
// it returns, so a rollback cannot also discard the failure audit.
func auditUploadFailure(g *gin.Context) {
	g.Next()
	if g.Writer.Status() < 400 {
		return
	}
	c := ctx.GetContext(g)
	if !c.GetContextIsManager() {
		return
	}
	db, err := appDB(c)
	if err != nil {
		return
	}
	var ids []string
	if id := c.GetString(uploadAuditTarget); id != "" {
		ids = []string{id}
	}
	if err = writeAudit(c, db, "upload", "", ids, "failure"); err != nil {
		logger.Errorf("Drive upload failure audit unavailable: %T", err)
	}
}

func writable(c *ctx.Context, parent string) (*gorm.DB, error) {
	db, err := appDB(c)
	if err != nil {
		return nil, err
	}
	if parent == "" {
		return nil, ErrInvalid
	}
	d, err := lookup(db, parent)
	if err != nil {
		return nil, err
	}
	if c.GetContextIsManager() {
		c.Set(uploadAuditTarget, d.ID)
	}
	if d.Type != Folder {
		return nil, ErrDenied
	}
	return db, check(c, db, d, auth.Create)
}

// Re-check the destination at commit, after potentially slow streaming.
func attach(c *ctx.Context, parent, name, task, source string, result *uploadResult) file.Binding {
	return func(db *gorm.DB, id string) error {
		targets := []string{parent}

		if _, err := destination(c, db, parent); err != nil {
			return err
		}
		if source != "" {
			d, err := lookup(db, source)
			if err != nil {
				return err
			}
			if !d.validFile() || *d.FileID != id {
				return ErrDenied
			}
			if err = check(c, db, d, auth.UsageWithRead); err != nil {
				return err
			}
			targets = append(targets, d.ID)
		}
		chosen, err := availableName(db, parent, "", name, File)
		if err != nil {
			return err
		}
		d := Drive{ParentID: parent, Name: chosen, Type: File, FileID: &id}
		if task != "" {
			d.UploadTaskID = &task
		}
		d.CreatorId = c.GetContextUserId()
		d.UpdaterId = d.CreatorId
		if err = db.Create(&d).Error; err != nil {
			return err
		}
		targets = append(targets, d.ID)
		result.DriveID, result.Name = d.ID, d.Name
		if c.GetContextIsManager() {
			return writeAudit(c, db, "upload", "", targets, "success")
		}
		return nil
	}
}

func reusable(c *ctx.Context, db *gorm.DB, r uploadInit) (string, string, error) {
	if len(r.Digest) != 64 {
		return "", "", file.ErrInvalidUpload
	}
	ids := db.Model(&file.File{}).Select("id").Where("sha256 = ? AND size = ?", strings.ToLower(r.Digest), *r.Size)
	var rows []Drive
	if err := db.Where("type = ? AND file_id IN (?)", File, ids).Find(&rows).Error; err != nil {
		return "", "", err
	}
	for _, d := range rows {
		err := check(c, db, d, auth.UsageWithRead)
		if err == nil {
			return d.ID, *d.FileID, nil
		}
		if !errors.Is(err, ErrDenied) {
			return "", "", err
		}
	}
	return "", "", nil
}

func initUpload(c *ctx.Context, r uploadInit) (any, error) {
	if r.Size == nil || !file.ValidName(r.Name) {
		return nil, ErrInvalid
	}
	db, err := writable(c, r.Parent)
	if err != nil {
		return nil, err
	}
	source, id, err := reusable(c, db, r)
	if err != nil {
		return nil, err
	}
	var res uploadResult
	plan, err := file.InitUploadBound(c, file.UploadRequest{Target: "drive:" + r.Parent, Name: r.Name, Size: *r.Size, SHA256: r.Digest, AuthorizedFileID: id}, attach(c, r.Parent, r.Name, "", source, &res))
	if err != nil {
		return nil, err
	}
	if res.DriveID != "" {
		plan.Name = res.Name
	}
	plan.FileID = ""
	res.UploadPlan = plan
	return res, nil
}

func uploadStream(g *gin.Context, part bool) (any, error) {
	c := ctx.GetContext(g)
	parent := g.Query("parent_id")
	if g.ContentType() != "application/octet-stream" {
		return nil, ErrInvalid
	}
	if _, err := writable(c, parent); err != nil {
		return nil, err
	}
	if part {
		n, err := strconv.ParseInt(g.Query("part_number"), 10, 64)
		if err != nil {
			return nil, ErrInvalid
		}
		err = file.UploadPart(c, "drive:"+parent, g.Query("task_id"), n, g.Request.Body)
		return gin.H{"part_number": n}, err
	}
	name := g.Query("name")
	if !file.ValidName(name) {
		return nil, ErrInvalid
	}
	var res uploadResult
	res.Mode = "ordinary"
	res.Size = g.Request.ContentLength
	_, err := file.UploadBound(c, name, res.Size, g.Query("sha256"), g.Request.Body, attach(c, parent, name, "", "", &res))
	return gin.H{"mode": res.Mode, "drive_id": res.DriveID, "name": res.Name, "size": res.Size}, err
}

func taskStatus(complete bool) func(*ctx.Context, uploadTask) (any, error) {
	return func(c *ctx.Context, r uploadTask) (any, error) {
		db, err := writable(c, r.Parent)
		if err != nil {
			return nil, err
		}
		target := "drive:" + r.Parent
		plan, err := file.UploadProgress(c, target, r.Task)
		if err != nil {
			return nil, err
		}
		if complete && plan.FileID == "" {
			var result uploadResult
			_, err = file.CompleteUploadBound(c, target, r.Task, attach(c, r.Parent, plan.Name, r.Task, "", &result))
			if err != nil {
				return nil, err
			}
			plan, err = file.UploadProgress(c, target, r.Task)
			if err != nil {
				return nil, err
			}
		}
		res := uploadResult{UploadPlan: plan}
		if plan.FileID != "" {
			var d Drive
			if err = db.Where("upload_task_id = ? AND file_id = ? AND parent_id = ?", r.Task, plan.FileID, r.Parent).Take(&d).Error; err != nil {
				return nil, err
			}
			res.DriveID = d.ID
			res.Name = d.Name
			res.FileID = ""
		}
		return res, nil
	}
}
