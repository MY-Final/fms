package relay

import (
	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type CostHandler struct {
	db  *gorm.DB
	svc *CostService
}

func NewCostHandler(db *gorm.DB, svc *CostService) *CostHandler {
	return &CostHandler{db: db, svc: svc}
}

func (h *CostHandler) RegisterRoutes(v1 *gin.RouterGroup) {
	group := v1.Group("/relay/costs")
	query := cauth.RequirePermission(h.db, "relay:cost:query")
	add := cauth.RequirePermission(h.db, "relay:cost:add")
	edit := cauth.RequirePermission(h.db, "relay:cost:edit")
	deletePerm := cauth.RequirePermission(h.db, "relay:cost:delete")
	group.GET("", query, h.Page)
	group.GET("/stats", query, h.Stats)
	group.GET("/providers", query, h.Providers)
	group.POST("", add, h.Create)
	group.PUT("/:id", edit, h.Update)
	group.DELETE("/:id", deletePerm, h.Delete)
}

func (h *CostHandler) Page(c *gin.Context) {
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

func (h *CostHandler) Stats(c *gin.Context) {
	vo, err := h.svc.Stats(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *CostHandler) Providers(c *gin.Context) {
	vo, err := h.svc.Providers(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *CostHandler) Create(c *gin.Context) {
	var dto CostCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateCost(c, dto) {
		return
	}
	id, err := h.svc.Create(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *CostHandler) Update(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto CostUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateCost(c, dto) {
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *CostHandler) Delete(c *gin.Context) {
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

func (h *CostHandler) parseQuery(c *gin.Context) (CostQueryDTO, bool) {
	query := CostQueryDTO{
		Keyword:  c.Query("keyword"),
		CostType: c.Query("costType"),
		Status:   c.Query("status"),
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
		func() string { return web.MaxLen(query.CostType, 32, "成本类型不合法") },
		func() string { return web.MaxLen(query.Status, 16, "状态不合法") },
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

func validateCost(c *gin.Context, dto CostCreateDTO) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Name, "请输入项目名称") },
		func() string { return web.MaxLen(dto.Name, 128, "项目名称最多 128 个字符") },
		func() string { return web.MaxLen(dto.Provider, 100, "服务商最多 100 个字符") },
		func() string {
			if dto.Amount == nil {
				return "请输入金额"
			}
			return ""
		},
		func() string {
			if dto.Amount != nil && dto.Amount.LessThanOrEqual(decimal.Zero) {
				return "金额必须大于 0"
			}
			return ""
		},
		func() string { return digitsValid(dto.Amount, 10, 2, "金额最多 10 位整数、2 位小数") },
		func() string { return digitsValid(dto.CnyAmount, 10, 2, "折合人民币最多 10 位整数、2 位小数") },
		func() string {
			if dto.PaidDate == nil || dto.PaidDate.IsZero() {
				return "请选择付款日期"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	)
}
