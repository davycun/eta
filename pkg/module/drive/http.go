package drive

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/davycun/eta/pkg/common/ctx"
	"github.com/davycun/eta/pkg/common/global"
	"github.com/davycun/eta/pkg/core/controller"
	"github.com/davycun/eta/pkg/module/authorize/auth"
	"github.com/davycun/eta/pkg/module/file"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func InitModule() {
	group := global.GetGin().Group("/drive")
	uploads := group.Group("/upload", auditUploadFailure)
	uploads.POST("", func(g *gin.Context) { result, err := uploadStream(g, false); respond(g, result, err) })
	uploads.POST("/init", handle(initUpload))
	uploads.POST("/part", func(g *gin.Context) { result, err := uploadStream(g, true); respond(g, result, err) })
	uploads.POST("/progress", handle(taskStatus(false)))
	uploads.POST("/complete", handle(taskStatus(true)))
	group.POST("/delete", handle(postDelete))
	group.POST("/delete_by_filters", handle(postDeleteFiltered))
	group.POST("/copy", handle(postCopy))
	group.POST("/access", func(g *gin.Context) { g.Header("Cache-Control", "no-store") }, handle(postAccess))
	group.POST("/query", handle(func(c *ctx.Context, q Query) (any, error) { return List(c, q) }))
	group.POST("/create", handle(postCreate))
	group.POST("/update", handle(postUpdate))
	group.POST("/update_by_filters", handle(postFiltered))
	group.POST("/grant", handle(func(c *ctx.Context, r grantRequest) (any, error) {
		return nil, Grant(c, r.ID, Subject{Table: r.ToTable, ID: r.ToID}, r.Bits)
	}))
	group.POST("/revoke", handle(func(c *ctx.Context, r subjectRequest) (any, error) {
		return nil, Revoke(c, r.ID, Subject{Table: r.ToTable, ID: r.ToID})
	}))
}

type subjectRequest struct {
	ID      string `json:"id"`
	ToTable string `json:"to_table"`
	ToID    string `json:"to_id"`
}
type grantRequest struct {
	subjectRequest
	Bits auth.Type `json:"auth_type"`
}

func handle[T any](call func(*ctx.Context, T) (any, error)) gin.HandlerFunc {
	return func(g *gin.Context) {
		c := ctx.GetContext(g)
		if _, e := appDB(c); e != nil {
			controller.Fail(g, 401, "请先登录", nil)
			return
		}
		dec := json.NewDecoder(http.MaxBytesReader(g.Writer, g.Request.Body, 1<<20))
		dec.DisallowUnknownFields()
		var req *T
		if dec.Decode(&req) != nil || req == nil || dec.Decode(new(any)) != io.EOF {
			controller.Fail(g, 400, "Drive 请求格式或字段错误", nil)
			return
		}
		result, err := call(c, *req)
		respond(g, result, err)
	}
}
func respond(g *gin.Context, result any, err error) {
	switch {
	case err == nil:
		controller.Success(g, result)
	case errors.Is(err, ErrDenied):
		controller.Fail(g, 403, ErrDenied.Error(), nil)
	case errors.Is(err, file.ErrDirectUnsupported):
		controller.Fail(g, 400, "存储不支持直接访问", nil)
	case errors.Is(err, ErrInvalid):
		controller.Fail(g, 400, ErrInvalid.Error(), nil)
	case errors.Is(err, ErrNotEmpty):
		controller.Fail(g, 409, ErrNotEmpty.Error(), nil)
	case errors.Is(err, ErrConflict):
		controller.Fail(g, 409, ErrConflict.Error(), nil)
	default:
		if g.FullPath() == "/drive/upload" || strings.HasPrefix(g.FullPath(), "/drive/upload/") {
			file.UploadFailure(g, err)
			return
		}
		controller.Fail(g, 500, "Drive 操作失败", nil)
	}
}

type createRequest struct {
	Data []struct {
		ParentID string `json:"parent_id"`
		Name     string `json:"name"`
		Type     int    `json:"type"`
	} `json:"data"`
}

func postCreate(c *ctx.Context, r createRequest) (any, error) {
	if len(r.Data) != 1 || r.Data[0].Type != Folder {
		return nil, ErrInvalid
	}
	v := r.Data[0]
	var d Drive
	var err error
	if v.ParentID == "" {
		d, err = CreateTeamRoot(c, v.Name)
	} else {
		d, err = CreateFolder(c, v.ParentID, v.Name)
	}
	if err != nil {
		return nil, err
	}
	return Page{ParentID: d.ParentID, Total: 1, Data: []Entry{entry(d)}}, nil
}

type updateRequest struct {
	Data []struct {
		ID        string `json:"id"`
		UpdatedAt int64  `json:"updated_at"`
		Patch
	} `json:"data"`
}

func postUpdate(c *ctx.Context, r updateRequest) (any, error) {
	if len(r.Data) == 0 {
		return nil, ErrInvalid
	}
	ids := make([]string, 0, len(r.Data))
	versions := map[string]int64{}
	patches := map[string]Patch{}
	for _, v := range r.Data {
		if v.ID == "" || v.UpdatedAt <= 0 || versions[v.ID] != 0 || v.Patch == (Patch{}) {
			return nil, ErrInvalid
		}
		ids = append(ids, v.ID)
		versions[v.ID] = v.UpdatedAt
		patches[v.ID] = v.Patch
	}
	return nil, updateMatching(c, func(tx *gorm.DB) *gorm.DB { return tx.Where("id IN ?", ids) }, len(ids), versions, func(id string) Patch { return patches[id] })
}

type driveFilter struct {
	Column   string          `json:"column"`
	Operator string          `json:"operator"`
	Value    json.RawMessage `json:"value"`
}
type filteredRequest struct {
	Filters []driveFilter `json:"filters"`
	Data    Patch         `json:"data"`
}

func postFiltered(c *ctx.Context, r filteredRequest) (any, error) {
	if r.Data == (Patch{}) {
		return nil, ErrInvalid
	}
	sel, err := parseSelection(r.Filters)
	if err != nil {
		return nil, err
	}
	return nil, UpdateByFilters(c, sel, r.Data)
}
func parseSelection(filters []driveFilter) (Selection, error) {
	var sel Selection
	for _, f := range filters {
		if f.Operator != "=" {
			return Selection{}, ErrInvalid
		}
		switch f.Column {
		case "parent_id":
			if sel.ParentID != "" || json.Unmarshal(f.Value, &sel.ParentID) != nil || sel.ParentID == "" {
				return Selection{}, ErrInvalid
			}
		case "name":
			if sel.Name != "" || json.Unmarshal(f.Value, &sel.Name) != nil || sel.Name == "" {
				return Selection{}, ErrInvalid
			}
		case "type":
			if sel.Type != 0 || json.Unmarshal(f.Value, &sel.Type) != nil || sel.Type == 0 {
				return Selection{}, ErrInvalid
			}
		default:
			return Selection{}, ErrInvalid
		}
	}
	return sel, nil
}
