package relay

import (
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type RevenueHandler struct {
	db  *gorm.DB
	svc *RevenueService
}

func NewRevenueHandler(db *gorm.DB, svc *RevenueService) *RevenueHandler {
	return &RevenueHandler{db: db, svc: svc}
}

func (h *RevenueHandler) RegisterRoutes(v1 *gin.RouterGroup) {
	group := v1.Group("/relay/revenues")
	query := cauth.RequirePermission(h.db, "relay:revenue:query")
	add := cauth.RequirePermission(h.db, "relay:revenue:add")
	edit := cauth.RequirePermission(h.db, "relay:revenue:edit")
	deletePerm := cauth.RequirePermission(h.db, "relay:revenue:delete")
	group.GET("", query, h.Page)
	group.GET("/stats", query, h.Stats)
	group.GET("/sites", query, h.Sites)
	group.GET("/customers", query, h.Customers)
	group.GET("/profit", query, h.Profit)
	group.GET("/campaigns", query, h.Campaigns)
	group.GET("/customers/profiles", query, h.ListCustomerProfiles)
	group.POST("/customers/profiles", edit, h.CreateCustomerProfile)
	group.PUT("/customers/profiles/:id", edit, h.UpdateCustomerProfile)
	group.DELETE("/customers/profiles/:id", edit, h.DeleteCustomerProfile)
	group.POST("", add, h.Create)
	group.PUT("/:id", edit, h.Update)
	group.PUT("/:id/settle", edit, h.Settle)
	group.DELETE("/:id", deletePerm, h.Delete)
}

func (h *RevenueHandler) Page(c *gin.Context) {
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

func (h *RevenueHandler) Stats(c *gin.Context) {
	vo, err := h.svc.Stats(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *RevenueHandler) Sites(c *gin.Context) {
	vo, err := h.svc.Sites(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *RevenueHandler) Create(c *gin.Context) {
	var dto RevenueCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateRevenue(c, dto) {
		return
	}
	id, err := h.svc.Create(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *RevenueHandler) Update(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto RevenueUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateRevenue(c, dto) {
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *RevenueHandler) Delete(c *gin.Context) {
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

type revenueSettleDTO struct {
	Settled bool `json:"settled"`
}

// Settle 标记渠道回款（settled=true）或撤销标记。
func (h *RevenueHandler) Settle(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto revenueSettleDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if err := h.svc.Settle(c.Request.Context(), id, dto.Settled); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *RevenueHandler) parseQuery(c *gin.Context) (RevenueQueryDTO, bool) {
	query := RevenueQueryDTO{
		Keyword:       c.Query("keyword"),
		Status:        c.Query("status"),
		Source:        c.Query("source"),
		SiteName:      c.Query("siteName"),
		PaymentMethod: c.Query("paymentMethod"),
		CustomerName:  c.Query("customerName"),
		Campaign:      c.Query("campaign"),
		Gift:          c.Query("gift"),
		Settled:       c.Query("settled"),
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
		func() string { return web.MaxLen(query.Status, 16, "收款状态不合法") },
		func() string { return web.MaxLen(query.Source, 32, "收入来源不合法") },
		func() string { return web.MaxLen(query.SiteName, 100, "站点名称最多 100 个字符") },
		func() string { return web.MaxLen(query.CustomerName, 100, "客户名最多 100 个字符") },
		func() string { return web.MaxLen(query.Campaign, 64, "活动批次最多 64 个字符") },
		func() string { return web.MaxLen(query.PaymentMethod, 32, "支付方式最多 32 个字符") },
		func() string { return web.MaxLen(query.Gift, 8, "类型筛选不合法") },
		func() string { return web.MaxLen(query.Settled, 8, "结算筛选不合法") },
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

func validateRevenue(c *gin.Context, dto RevenueCreateDTO) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.MaxLen(dto.SiteName, 100, "站点名称最多 100 个字符") },
		func() string { return web.MaxLen(dto.CustomerName, 128, "下单用户最多 128 个字符") },
		func() string {
			if dto.Amount == nil {
				return "请输入实收金额"
			}
			if dto.Amount.LessThan(decimal.Zero) {
				return "实收金额不能为负数"
			}
			source := strings.ToLower(strings.TrimSpace(dto.Source))
			if source != "manual" && source != "subscription" &&
				dto.Amount.LessThan(decimal.RequireFromString("0.01")) {
				return "实收金额必须大于 0"
			}
			return ""
		},
		func() string { return digitsValid(dto.Amount, 10, 2, "实收金额最多 10 位整数、2 位小数") },
		func() string {
			if dto.QuotaAmount != nil && dto.QuotaAmount.LessThan(decimal.RequireFromString("0.01")) {
				return "发放额度必须大于 0"
			}
			return ""
		},
		func() string {
			return digitsValid(dto.QuotaAmount, 10, 2, "发放额度最多 10 位整数、2 位小数")
		},
		func() string { return web.MaxLen(dto.QuotaCurrency, 8, "币种最多 8 个字符") },
		func() string {
			if dto.ReceivedTime == nil || dto.ReceivedTime.IsZero() {
				return "请选择收款时间"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.PaymentMethod, 32, "支付方式最多 32 个字符") },
		func() string { return web.MaxLen(dto.TradeNo, 128, "订单号最多 128 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	)
}

// Customers 客户台账：按 customer_name 聚合收入与签到。
func (h *RevenueHandler) Customers(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query := CustomerQueryDTO{
		Keyword:         c.Query("keyword"),
		SiteName:        c.Query("siteName"),
		OnlyWithPending: strings.EqualFold(c.Query("onlyWithPending"), "true"),
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
		func() string { return web.MaxLen(query.SiteName, 100, "站点名最多 100 个字符") },
	) {
		return
	}
	result, err := h.svc.Customers(c.Request.Context(), page, query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

// Campaigns 活动批次收入效果汇总。
func (h *RevenueHandler) Campaigns(c *gin.Context) {
	result, err := h.svc.Campaigns(c.Request.Context(), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}
