package relay

import (
	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type CheckinHandler struct {
	db  *gorm.DB
	svc *CheckinService
}

func NewCheckinHandler(db *gorm.DB, svc *CheckinService) *CheckinHandler {
	return &CheckinHandler{db: db, svc: svc}
}

func (h *CheckinHandler) RegisterRoutes(v1 *gin.RouterGroup) {
	group := v1.Group("/relay/checkins")
	query := cauth.RequirePermission(h.db, "relay:checkin:query")
	add := cauth.RequirePermission(h.db, "relay:checkin:add")
	edit := cauth.RequirePermission(h.db, "relay:checkin:edit")
	deletePerm := cauth.RequirePermission(h.db, "relay:checkin:delete")
	group.GET("", query, h.Page)
	group.GET("/stats", query, h.Stats)
	group.GET("/sites", query, h.Sites)
	group.GET("/details", query, h.Details)
	group.GET("/leaderboard", query, h.Leaderboard)
	group.POST("", add, h.Create)
	group.PUT("/:id", edit, h.Update)
	group.DELETE("/:id", deletePerm, h.Delete)
}

func (h *CheckinHandler) Page(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query, ok := h.parseQuery(c)
	if !ok {
		return
	}
	result, err := h.svc.Page(c.Request.Context(), page, query)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *CheckinHandler) Stats(c *gin.Context) {
	vo, err := h.svc.Stats(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *CheckinHandler) Sites(c *gin.Context) {
	vo, err := h.svc.Sites(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *CheckinHandler) Details(c *gin.Context) {
	siteName := c.Query("siteName")
	keyword := c.Query("keyword")
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(siteName, 100, "站点名称最多 100 个字符") },
		func() string { return web.MaxLen(keyword, 64, "关键词最多 64 个字符") },
	) {
		return
	}
	date, ok := parseDate(c, "date")
	if !ok {
		return
	}
	vo, err := h.svc.Details(c.Request.Context(), siteName, date, keyword)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *CheckinHandler) Leaderboard(c *gin.Context) {
	query, ok := h.parseQuery(c)
	if !ok {
		return
	}
	vo, err := h.svc.Leaderboard(c.Request.Context(), query)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *CheckinHandler) Create(c *gin.Context) {
	var dto CheckinCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateCheckin(c, dto) {
		return
	}
	id, err := h.svc.Create(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *CheckinHandler) Update(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto CheckinUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateCheckin(c, dto) {
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *CheckinHandler) Delete(c *gin.Context) {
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

func (h *CheckinHandler) parseQuery(c *gin.Context) (CheckinQueryDTO, bool) {
	query := CheckinQueryDTO{
		Keyword:  c.Query("keyword"),
		SiteName: c.Query("siteName"),
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
		func() string { return web.MaxLen(query.SiteName, 100, "站点名称最多 100 个字符") },
	) {
		return query, false
	}
	var ok bool
	if query.FromDate, ok = parseDate(c, "fromDate"); !ok {
		return query, false
	}
	if query.ToDate, ok = parseDate(c, "toDate"); !ok {
		return query, false
	}
	return query, true
}

func validateCheckin(c *gin.Context, dto CheckinCreateDTO) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.MaxLen(dto.SiteName, 100, "站点名称最多 100 个字符") },
		func() string { return web.MaxLen(dto.CustomerName, 128, "用户或汇总标识最多 128 个字符") },
		func() string {
			if dto.CheckinDate == nil || dto.CheckinDate.IsZero() {
				return "请选择签到日期"
			}
			return ""
		},
		func() string {
			if dto.CheckinCount < 0 {
				return "签到人次不能为负数"
			}
			return ""
		},
		func() string {
			if dto.QuotaAmount == nil {
				return "请输入奖励额度"
			}
			return ""
		},
		func() string {
			if dto.QuotaAmount != nil && dto.QuotaAmount.LessThanOrEqual(decimal.Zero) {
				return "奖励额度必须大于 0"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.QuotaCurrency, 8, "额度单位最多 8 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	)
}
