package note

import (
	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/export"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db  *gorm.DB
	svc *Service
}

func NewHandler(db *gorm.DB, svc *Service) *Handler { return &Handler{db: db, svc: svc} }

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	group := v1.Group("/notes")
	query := cauth.RequirePermission(h.db, "note:item:query")
	group.GET("", query, h.Page)
	group.GET("/export", query, h.Export)
	group.POST("", cauth.RequirePermission(h.db, "note:item:add"), h.Create)
	group.PUT("/:id", cauth.RequirePermission(h.db, "note:item:edit"), h.Update)
	group.PATCH("/:id/pin", cauth.RequirePermission(h.db, "note:item:edit"), h.Pin)
	group.DELETE("/:id", cauth.RequirePermission(h.db, "note:item:delete"), h.Delete)
}

func (h *Handler) Page(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query := QueryDTO{Keyword: c.Query("keyword")}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 120, "关键词最多 120 个字符") },
	) {
		return
	}
	if value, ok := web.ParseQueryBool(c, "pinned"); !ok {
		return
	} else {
		query.Pinned = value
	}
	if query.FromDate, query.ToDate, ok = web.ParseDateRangeQuery(c); !ok {
		return
	}
	result, err := h.svc.Page(c.Request.Context(), page, query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) Export(c *gin.Context) {
	kw := c.Query("keyword")
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(kw, 120, "关键词最多 120 个字符") },
	) {
		return
	}
	headers, rows, err := h.svc.Export(c.Request.Context(), kw, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	if err := export.WriteResponse(c, c.Query("format"), "notes", "记事本", headers, rows); err != nil {
		api.Fail(c, err)
	}
}

func (h *Handler) Create(c *gin.Context) {
	var dto CreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateNote(c, dto.Title, dto.Content) {
		return
	}
	id, err := h.svc.Create(c.Request.Context(), dto, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) Update(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto UpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateNote(c, dto.Title, dto.Content) {
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, dto, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

type PinDTO struct {
	Pinned bool `json:"pinned"`
}

func (h *Handler) Pin(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto PinDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if err := h.svc.SetPinned(c.Request.Context(), id, dto.Pinned, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) Delete(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func validateNote(c *gin.Context, title string, content *string) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(title, "标题不能为空") },
		func() string { return web.MaxLen(title, 120, "标题最多 120 个字符") },
		func() string {
			if content != nil && len([]rune(*content)) > 200000 {
				return "内容过长"
			}
			return ""
		},
	)
}
