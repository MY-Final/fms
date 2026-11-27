package dict

import (
	"strconv"
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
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
	group := v1.Group("/system/dict")
	query := cauth.RequirePermission(h.db, "system:dict:query")
	add := cauth.RequirePermission(h.db, "system:dict:add")
	edit := cauth.RequirePermission(h.db, "system:dict:edit")
	deletePerm := cauth.RequirePermission(h.db, "system:dict:delete")
	group.GET("/types", query, h.Types)
	group.GET("/items", query, h.Items)
	group.POST("/items", add, h.Create)
	group.PUT("/items/:id", edit, h.Update)
	group.PUT("/items/:id/status", edit, h.UpdateStatus)
	group.DELETE("/items/:id", deletePerm, h.Delete)
}

func (h *Handler) Types(c *gin.Context) {
	vo, err := h.svc.Types(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) Items(c *gin.Context) {
	query := QueryDTO{DictType: c.Query("dictType"), Keyword: c.Query("keyword")}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(query.DictType, "字典类型不能为空") },
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
	) {
		return
	}
	if value, ok := web.ParseQueryBool(c, "includeDisabled"); !ok {
		return
	} else {
		query.IncludeDisabled = value
	}
	vo, err := h.svc.Items(c.Request.Context(), query)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) Create(c *gin.Context) {
	var dto CreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.DictType, "字典类型不能为空") },
		func() string { return web.MaxLen(dto.DictType, 64, "字典类型最多 64 个字符") },
		func() string { return web.MaxLen(dto.ItemValue, 64, "业务值最多 64 个字符") },
		func() string { return web.Required(dto.ItemLabel, "名称不能为空") },
		func() string { return web.MaxLen(dto.ItemLabel, 64, "名称最多 64 个字符") },
		func() string { return web.Color(dto.Color) },
		func() string { return nonNegative(dto.Sort, "排序不能小于 0") },
		func() string { return statusValid(dto.Status) },
		func() string { return web.MaxLen(dto.Remark, 255, "备注最多 255 个字符") },
	) {
		return
	}
	id, err := h.svc.Create(c.Request.Context(), dto)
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
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.ItemLabel, "名称不能为空") },
		func() string { return web.MaxLen(dto.ItemLabel, 64, "名称最多 64 个字符") },
		func() string { return web.Color(dto.Color) },
		func() string { return nonNegative(dto.Sort, "排序不能小于 0") },
		func() string { return statusValid(dto.Status) },
		func() string { return web.MaxLen(dto.Remark, 255, "备注最多 255 个字符") },
	) {
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) UpdateStatus(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var body struct {
		Status *int `json:"status"`
	}
	if !api.BindJSON(c, &body) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string {
			if body.Status == nil {
				return "状态不能为空"
			}
			return statusValid(body.Status)
		},
	) {
		return
	}
	if err := h.svc.UpdateStatus(c.Request.Context(), id, *body.Status); err != nil {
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
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func nonNegative(value *int, message string) string {
	if value != nil && *value < 0 {
		return message
	}
	return ""
}

func statusValid(value *int) string {
	if value != nil && *value != 0 && *value != 1 {
		return "状态非法"
	}
	return ""
}

var _ = strconv.Itoa
var _ = strings.TrimSpace
