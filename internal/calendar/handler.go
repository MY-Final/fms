package calendar

import (
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db       *gorm.DB
	svc      *Service
	timeline *TimelineService
}

func NewHandler(db *gorm.DB, svc *Service, timelineSvc *TimelineService) *Handler {
	return &Handler{db: db, svc: svc, timeline: timelineSvc}
}

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	group := v1.Group("/calendar/items")
	group.GET("", cauth.RequirePermission(h.db, "calendar:item:query"), h.List)
	group.POST("", cauth.RequirePermission(h.db, "calendar:item:add"), h.Create)
	group.PUT("/:id", cauth.RequirePermission(h.db, "calendar:item:edit"), h.Update)
	group.PUT("/:id/status", cauth.RequirePermission(h.db, "calendar:item:edit"), h.UpdateStatus)
	group.DELETE("/:id", cauth.RequirePermission(h.db, "calendar:item:delete"), h.Delete)

	if h.timeline != nil {
		v1.GET("/calendar/timeline",
			cauth.RequirePermission(h.db, "calendar:item:query"), h.Timeline)
	}
}

// Timeline 聚合各模块业务事件，与日历条目合并展示。
func (h *Handler) Timeline(c *gin.Context) {
	var start, end *api.Date
	var ok bool
	if start, ok = web.ParseDateQuery(c, "startDate"); !ok {
		return
	}
	if end, ok = web.ParseDateQuery(c, "endDate"); !ok {
		return
	}
	result, err := h.timeline.Range(c.Request.Context(), TimelineQueryDTO{StartDate: start, EndDate: end},
		cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) List(c *gin.Context) {
	query := QueryDTO{ItemType: c.Query("itemType"), Status: c.Query("status"), Keyword: c.Query("keyword")}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.ItemType, 16, "类型非法") },
		func() string { return web.MaxLen(query.Status, 16, "状态非法") },
		func() string { return web.MaxLen(query.Keyword, 120, "关键词最多 120 个字符") },
	) {
		return
	}
	var ok bool
	if query.StartDate, ok = parseDate(c, "startDate"); !ok {
		return
	}
	if query.EndDate, ok = parseDate(c, "endDate"); !ok {
		return
	}
	vo, err := h.svc.List(c.Request.Context(), query, cauth.SessionFrom(c))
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
	if !validateItem(c, dto.ItemType, dto.Title, dto.Description, dto.StartTime, dto.Status,
		dto.Priority, dto.Color) {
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
	if !validateItem(c, dto.ItemType, dto.Title, dto.Description, dto.StartTime, dto.Status,
		dto.Priority, dto.Color) {
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, dto, cauth.SessionFrom(c)); err != nil {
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
	var dto StatusDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Status, "状态不能为空") },
		func() string {
			value := strings.ToUpper(strings.TrimSpace(dto.Status))
			if value != "OPEN" && value != "DONE" && value != "CANCELLED" {
				return "状态非法"
			}
			return ""
		},
	) {
		return
	}
	if err := h.svc.UpdateStatus(c.Request.Context(), id, dto.Status, cauth.SessionFrom(c)); err != nil {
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

func validateItem(c *gin.Context, itemType, title, description string, start *api.Time,
	status, priority, color string) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(itemType, "类型不能为空") },
		func() string {
			value := strings.ToUpper(strings.TrimSpace(itemType))
			if value != "EVENT" && value != "TASK" {
				return "类型只能是 EVENT 或 TASK"
			}
			return ""
		},
		func() string { return web.Required(title, "标题不能为空") },
		func() string { return web.MaxLen(title, 120, "标题最多 120 个字符") },
		func() string { return web.MaxLen(description, 2000, "描述最多 2000 个字符") },
		func() string {
			if start == nil {
				return "开始时间不能为空"
			}
			return ""
		},
		func() string { return web.MaxLen(status, 16, "状态非法") },
		func() string { return web.MaxLen(priority, 16, "优先级非法") },
		func() string { return web.Color(color) },
	)
}

func parseDate(c *gin.Context, name string) (*api.Date, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	parsed, err := api.ParseDate(raw)
	if err != nil {
		web.FailParam(c, "参数 "+name+" 格式不正确，期望类型 LocalDate")
		return nil, false
	}
	date := api.Date{Time: parsed}
	return &date, true
}
