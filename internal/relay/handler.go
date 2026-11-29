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

type Handler struct {
	db  *gorm.DB
	svc *Service
}

func NewHandler(db *gorm.DB, svc *Service) *Handler { return &Handler{db: db, svc: svc} }

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	group := v1.Group("/relay/recharges")
	query := cauth.RequirePermission(h.db, "relay:recharge:query")
	add := cauth.RequirePermission(h.db, "relay:recharge:add")
	edit := cauth.RequirePermission(h.db, "relay:recharge:edit")
	deletePerm := cauth.RequirePermission(h.db, "relay:recharge:delete")
	group.GET("", query, h.Page)
	group.GET("/stats", query, h.Stats)
	group.GET("/platforms", query, h.Platforms)
	group.POST("", add, h.Create)
	group.POST("/settle", edit, h.Settle)
	group.PUT("/:id", edit, h.Update)
	group.DELETE("/:id", deletePerm, h.Delete)

	invGroup := v1.Group("/relay/inventory")
	invGroup.GET("", query, h.InventoryOverview)
	invGroup.PUT("", edit, h.UpsertInventory)
}

func (h *Handler) Page(c *gin.Context) {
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

func (h *Handler) Stats(c *gin.Context) {
	vo, err := h.svc.Stats(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) Platforms(c *gin.Context) {
	vo, err := h.svc.Platforms(c.Request.Context())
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
	if !validateRelay(c, dto) {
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
	if !validateRelay(c, dto) {
		return
	}
	if err := h.svc.Update(c.Request.Context(), id, dto); err != nil {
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

func (h *Handler) Settle(c *gin.Context) {
	var dto SettleDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string {
			if len(dto.IDs) == 0 {
				return "请选择需要结算的记录"
			}
			return ""
		},
		func() string { return digitsValid(dto.TotalPaidAmount, 10, 2, "实付总额最多 10 位整数、2 位小数") },
		func() string { return web.MaxLen(dto.PaymentChannel, 32, "支付方式最多 32 个字符") },
		func() string { return web.MaxLen(dto.TransactionNo, 64, "订单号最多 64 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	) {
		return
	}
	count, err := h.svc.Settle(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, map[string]int64{"settledCount": count})
}

func (h *Handler) parseQuery(c *gin.Context) (QueryDTO, bool) {
	query := QueryDTO{
		Keyword:         c.Query("keyword"),
		Status:          c.Query("status"),
		Platform:        c.Query("platform"),
		SettlementType:  c.Query("settlementType"),
		SettlementMonth: c.Query("settlementMonth"),
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
		func() string { return web.MaxLen(query.Status, 16, "充值状态不合法") },
		func() string { return web.MaxLen(query.Platform, 100, "上游平台最多 100 个字符") },
		func() string { return web.MaxLen(query.SettlementType, 16, "结算方式不合法") },
		func() string { return web.MaxLen(query.SettlementMonth, 7, "账期格式应为 YYYY-MM") },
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

func validateRelay(c *gin.Context, dto CreateDTO) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Platform, "请选择或输入上游平台") },
		func() string { return web.MaxLen(dto.Platform, 100, "上游平台最多 100 个字符") },
		func() string { return web.MaxLen(dto.AccountLabel, 128, "账号或分组最多 128 个字符") },
		func() string {
			if dto.Amount == nil {
				return "请输入实付金额"
			}
			isCredit := strings.EqualFold(strings.TrimSpace(dto.SettlementType), SettlementCredit)
			if isCredit {
				if dto.Amount.IsNegative() {
					return "垫资金额不能为负数"
				}
				return ""
			}
			if dto.Amount.LessThan(decimal.RequireFromString("0.01")) {
				return "实付金额必须大于 0"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.SettlementType, 16, "结算方式不合法") },
		func() string { return web.MaxLen(dto.SettlementMonth, 7, "账期格式应为 YYYY-MM") },
		func() string { return digitsValid(dto.Amount, 10, 2, "实付金额最多 10 位整数、2 位小数") },
		func() string {
			if dto.CreditAmount != nil && dto.CreditAmount.LessThan(decimal.RequireFromString("0.01")) {
				return "到账额度必须大于 0"
			}
			return ""
		},
		func() string {
			return digitsValid(dto.CreditAmount, 10, 2, "到账额度最多 10 位整数、2 位小数")
		},
		func() string { return web.MaxLen(dto.CreditCurrency, 8, "到账币种最多 8 个字符") },
		func() string {
			if dto.PaidTime == nil {
				return "请选择充值时间"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.PaymentChannel, 32, "支付方式最多 32 个字符") },
		func() string { return web.MaxLen(dto.TransactionNo, 64, "订单号最多 64 个字符") },
		func() string { return web.MaxLen(dto.Status, 16, "充值状态不合法") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	)
}

func digitsValid(value *decimal.Decimal, integerDigits, fractionDigits int, message string) string {
	if value == nil {
		return ""
	}
	if value.Exponent() < int32(-fractionDigits) {
		return message
	}
	plain := value.Abs().Truncate(int32(fractionDigits)).String()
	if len(strings.Split(plain, ".")[0]) > integerDigits {
		return message
	}
	return ""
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

func (h *Handler) InventoryOverview(c *gin.Context) {
	vo, err := h.svc.InventoryOverview(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) UpsertInventory(c *gin.Context) {
	var dto InventoryUpsertDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Platform, "平台名称不能为空") },
		func() string { return web.MaxLen(dto.Platform, 64, "平台名称最多 64 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	) {
		return
	}
	if err := h.svc.UpsertInventory(c.Request.Context(), dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}
