package subscription

import (
	"strconv"
	"strings"

	"fms-go/internal/common/api"
	"fms-go/internal/common/importer"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/export"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Handler struct {
	db       *gorm.DB
	items    *ItemService
	payments *PaymentService
}

func NewHandler(db *gorm.DB, items *ItemService, payments *PaymentService) *Handler {
	return &Handler{db: db, items: items, payments: payments}
}

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	itemQuery := cauth.RequirePermission(h.db, "subscription:item:query")
	itemAdd := cauth.RequirePermission(h.db, "subscription:item:add")
	itemEdit := cauth.RequirePermission(h.db, "subscription:item:edit")
	itemDelete := cauth.RequirePermission(h.db, "subscription:item:delete")
	paymentQuery := cauth.RequirePermission(h.db, "subscription:payment:query")
	paymentAdd := cauth.RequirePermission(h.db, "subscription:payment:add")
	paymentEdit := cauth.RequirePermission(h.db, "subscription:payment:edit")
	paymentDelete := cauth.RequirePermission(h.db, "subscription:payment:delete")

	items := v1.Group("/subscription/items")
	items.GET("", itemQuery, h.PageItems)
	items.GET("/stats", itemQuery, h.Stats)
	items.GET("/export", itemQuery, h.ExportItems)
	items.GET("/import/template", itemQuery, h.ImportTemplate)
	items.POST("/import", itemAdd, h.ImportItems)
	items.GET("/:id", itemQuery, h.Detail)
	items.GET("/:id/payments", paymentQuery, h.ItemPayments)
	items.POST("", itemAdd, h.CreateItem)
	items.PUT("/:id", itemEdit, h.UpdateItem)
	items.PUT("/:id/status", itemEdit, h.UpdateStatus)
	items.POST("/:id/renew", itemEdit, h.Renew)
	items.DELETE("/:id", itemDelete, h.DeleteItem)

	payments := v1.Group("/subscription/payments")
	payments.GET("", paymentQuery, h.PagePayments)
	payments.POST("", paymentAdd, h.CreatePayment)
	payments.PUT("/:id", paymentEdit, h.UpdatePayment)
	payments.DELETE("/:id", paymentDelete, h.DeletePayment)
}

func (h *Handler) PageItems(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query, ok := h.parseItemQuery(c)
	if !ok {
		return
	}
	result, err := h.items.Page(c.Request.Context(), page, query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) Stats(c *gin.Context) {
	result, err := h.items.Stats(c.Request.Context(), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) ExportItems(c *gin.Context) {
	query, ok := h.parseItemQuery(c)
	if !ok {
		return
	}
	headers, rows, err := h.items.Export(c.Request.Context(), query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	if err := export.WriteResponse(c, c.Query("format"), "subscriptions", "会员订阅", headers, rows); err != nil {
		api.Fail(c, err)
	}
}

func (h *Handler) Detail(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	vo, err := h.items.Detail(c.Request.Context(), id, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) ItemPayments(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	vo, err := h.items.Payments(c.Request.Context(), id, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) CreateItem(c *gin.Context) {
	var dto ItemCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateItem(c, dto.Name, dto.Vendor, dto.Category, dto.Plan, dto.AccountLabel, dto.OwnerName,
		dto.BillingCycle, dto.Price, dto.Currency, dto.ExchangeRate, dto.Fee, dto.StartDate,
		dto.Status, dto.PaymentChannel, dto.RemindDays, dto.Seats, dto.Website, dto.Tags, dto.Remark) {
		return
	}
	id, err := h.items.Create(c.Request.Context(), dto, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) UpdateItem(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto ItemUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateItem(c, dto.Name, dto.Vendor, dto.Category, dto.Plan, dto.AccountLabel, dto.OwnerName,
		dto.BillingCycle, dto.Price, dto.Currency, dto.ExchangeRate, dto.Fee, dto.StartDate,
		dto.Status, dto.PaymentChannel, dto.RemindDays, dto.Seats, dto.Website, dto.Tags, dto.Remark) {
		return
	}
	if err := h.items.Update(c.Request.Context(), id, dto, cauth.SessionFrom(c)); err != nil {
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
	var dto StatusUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if web.Required(dto.Status, "状态不能为空") != "" {
		web.FailParam(c, "状态不能为空")
		return
	}
	if err := h.items.UpdateStatus(c.Request.Context(), id, dto.Status, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) Renew(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto RenewDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return decimalMin(dto.Amount, "金额不能为负数") },
		func() string { return decimalDigits(dto.Amount, 10, 2, "金额最多 10 位整数、2 位小数") },
		func() string { return web.MaxLen(dto.Currency, 8, "币种非法") },
		func() string { return rateValid(dto.ExchangeRate) },
		func() string { return feeValid(dto.Fee) },
		func() string { return web.MaxLen(dto.PaymentChannel, 32, "支付渠道最多 32 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	) {
		return
	}
	if err := h.items.Renew(c.Request.Context(), id, dto, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) DeleteItem(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.items.Delete(c.Request.Context(), id, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) PagePayments(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query, ok := h.parsePaymentQuery(c)
	if !ok {
		return
	}
	result, err := h.payments.Page(c.Request.Context(), page, query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}

func (h *Handler) CreatePayment(c *gin.Context) {
	var dto PaymentCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if dto.SubscriptionID == nil || *dto.SubscriptionID == 0 {
		web.FailParam(c, "订阅不能为空")
		return
	}
	if !validatePayment(c, dto.Amount, dto.Currency, dto.ExchangeRate, dto.Fee, dto.PaidDate,
		dto.PaymentChannel, dto.TransactionNo, dto.Remark) {
		return
	}
	id, err := h.payments.Create(c.Request.Context(), dto, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) UpdatePayment(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto PaymentUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validatePayment(c, dto.Amount, dto.Currency, dto.ExchangeRate, dto.Fee, dto.PaidDate,
		dto.PaymentChannel, dto.TransactionNo, dto.Remark) {
		return
	}
	if err := h.payments.Update(c.Request.Context(), id, dto, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) DeletePayment(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.payments.Delete(c.Request.Context(), id, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func validateItem(c *gin.Context, name, vendor, category, plan, accountLabel, ownerName, cycle string,
	price *decimal.Decimal, currency string, rate, fee *decimal.Decimal, start *api.Date,
	status, channel string, remindDays, seats *int, website, tags, remark string) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(name, "订阅名称不能为空") },
		func() string { return web.MaxLen(name, 100, "订阅名称最多 100 个字符") },
		func() string { return web.Required(vendor, "服务商不能为空") },
		func() string { return web.MaxLen(vendor, 64, "服务商最多 64 个字符") },
		func() string { return web.MaxLen(category, 32, "分类非法") },
		func() string { return web.MaxLen(plan, 64, "套餐最多 64 个字符") },
		func() string { return web.MaxLen(accountLabel, 128, "账号标识最多 128 个字符") },
		func() string { return web.MaxLen(ownerName, 64, "使用人最多 64 个字符") },
		func() string { return web.MaxLen(cycle, 16, "计费周期非法") },
		func() string {
			if price == nil {
				return "价格不能为空"
			}
			return ""
		},
		func() string { return decimalMin(price, "价格不能为负数") },
		func() string { return decimalDigits(price, 10, 2, "价格最多 10 位整数、2 位小数") },
		func() string { return web.MaxLen(currency, 8, "币种非法") },
		func() string { return rateValid(rate) },
		func() string { return feeValid(fee) },
		func() string {
			if start == nil {
				return "开始日期不能为空"
			}
			return ""
		},
		func() string { return web.MaxLen(status, 16, "订阅状态非法") },
		func() string { return web.MaxLen(channel, 32, "支付渠道最多 32 个字符") },
		func() string {
			if remindDays == nil {
				return ""
			}
			if *remindDays < 0 {
				return "提醒天数不能小于 0"
			}
			if *remindDays > 365 {
				return "提醒天数不能超过 365"
			}
			return ""
		},
		func() string {
			if seats == nil {
				return ""
			}
			if *seats < 1 {
				return "席位数至少为 1"
			}
			if *seats > 1000 {
				return "席位数不能超过 1000"
			}
			return ""
		},
		func() string { return web.MaxLen(website, 255, "网址最多 255 个字符") },
		func() string { return web.MaxLen(tags, 255, "标签最多 255 个字符") },
		func() string { return web.MaxLen(remark, 500, "备注最多 500 个字符") },
	)
}

func validatePayment(c *gin.Context, amount *decimal.Decimal, currency string, rate, fee *decimal.Decimal,
	paidDate *api.Date, channel, transactionNo, remark string) bool {
	return web.Validate(web.Failer(c),
		func() string {
			if amount == nil {
				return "金额不能为空"
			}
			return ""
		},
		func() string { return decimalDigits(amount, 10, 2, "金额最多 10 位整数、2 位小数") },
		func() string { return web.Required(currency, "币种不能为空") },
		func() string { return web.MaxLen(currency, 8, "币种非法") },
		func() string { return rateValid(rate) },
		func() string { return feeValid(fee) },
		func() string {
			if paidDate == nil {
				return "支付日期不能为空"
			}
			return ""
		},
		func() string { return web.MaxLen(channel, 32, "支付渠道最多 32 个字符") },
		func() string { return web.MaxLen(transactionNo, 64, "交易号最多 64 个字符") },
		func() string { return web.MaxLen(remark, 500, "备注最多 500 个字符") },
	)
}

func (h *Handler) parseItemQuery(c *gin.Context) (ItemQueryDTO, bool) {
	query := ItemQueryDTO{
		Keyword: c.Query("keyword"), Category: c.Query("category"),
		Status: c.Query("status"), BillingCycle: c.Query("billingCycle"),
		SortBy: c.Query("sortBy"), SortOrder: c.Query("sortOrder"),
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
		func() string { return web.MaxLen(query.Category, 32, "分类非法") },
		func() string { return web.MaxLen(query.Status, 16, "状态非法") },
		func() string { return web.MaxLen(query.BillingCycle, 16, "计费周期非法") },
		func() string { return web.MaxLen(query.SortBy, 32, "排序字段非法") },
		func() string { return sortOrderValid(query.SortOrder) },
	) {
		return query, false
	}
	if value, ok := parseQueryBool(c, "autoRenew"); !ok {
		return query, false
	} else {
		query.AutoRenew = value
	}
	return query, true
}

func (h *Handler) parsePaymentQuery(c *gin.Context) (PaymentQueryDTO, bool) {
	query := PaymentQueryDTO{
		Keyword: c.Query("keyword"), SortBy: c.Query("sortBy"), SortOrder: c.Query("sortOrder"),
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
		func() string { return web.MaxLen(query.SortBy, 32, "排序字段非法") },
		func() string { return sortOrderValid(query.SortOrder) },
	) {
		return query, false
	}
	if raw := strings.TrimSpace(c.Query("subscriptionId")); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			web.FailParam(c, "参数 subscriptionId 格式不正确，期望类型 Long")
			return query, false
		}
		id := api.ID(value)
		query.SubscriptionID = &id
	}
	var ok bool
	if query.FromDate, ok = parseDateQuery(c, "fromDate"); !ok {
		return query, false
	}
	if query.ToDate, ok = parseDateQuery(c, "toDate"); !ok {
		return query, false
	}
	return query, true
}

func parseDateQuery(c *gin.Context, name string) (*api.Date, bool) {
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

func parseQueryBool(c *gin.Context, name string) (*bool, bool) {
	raw := strings.TrimSpace(c.Query(name))
	if raw == "" {
		return nil, true
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		web.FailParam(c, "参数 "+name+" 格式不正确，期望类型 Boolean")
		return nil, false
	}
	return &value, true
}

func sortOrderValid(value string) string {
	if value != "" && !strings.EqualFold(value, "asc") && !strings.EqualFold(value, "desc") {
		return "排序方向只能是 asc 或 desc"
	}
	return ""
}

func decimalMin(value *decimal.Decimal, message string) string {
	if value != nil && value.IsNegative() {
		return message
	}
	return ""
}

func decimalDigits(value *decimal.Decimal, integerDigits, fractionDigits int, message string) string {
	if value == nil {
		return ""
	}
	if value.Exponent() < int32(-fractionDigits) {
		return message
	}
	plain := value.Abs().Truncate(int32(fractionDigits))
	if len(strings.Split(plain.String(), ".")[0]) > integerDigits {
		return message
	}
	return ""
}

func rateValid(rate *decimal.Decimal) string {
	if rate == nil {
		return ""
	}
	if rate.LessThanOrEqual(decimal.Zero) {
		return "汇率必须大于 0"
	}
	return decimalDigits(rate, 8, 4, "汇率最多 8 位整数、4 位小数")
}

func feeValid(fee *decimal.Decimal) string {
	if fee == nil {
		return ""
	}
	if fee.IsNegative() {
		return "手续费不能为负数"
	}
	return decimalDigits(fee, 10, 2, "手续费最多 10 位整数、2 位小数")
}

// ImportTemplate 输出订阅导入模板。
func (h *Handler) ImportTemplate(c *gin.Context) {
	headers, sample := BuildImportTemplate()
	importer.WriteTemplate(c, c.Query("format"), "subscription-import-template", "订阅导入模板", headers, sample)
}

// ImportItems 批量导入订阅。
func (h *Handler) ImportItems(c *gin.Context) {
	data, filename, ok := importer.ReadUpload(c)
	if !ok {
		return
	}
	res, err := h.items.Import(c.Request.Context(), data, filename, c.PostForm("mode"), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, res)
}
