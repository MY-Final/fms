package bill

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
	db  *gorm.DB
	svc *Service
}

func NewHandler(db *gorm.DB, svc *Service) *Handler { return &Handler{db: db, svc: svc} }

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	group := v1.Group("/bill/items")
	query := cauth.RequirePermission(h.db, "bill:item:query")
	add := cauth.RequirePermission(h.db, "bill:item:add")
	edit := cauth.RequirePermission(h.db, "bill:item:edit")
	deletePerm := cauth.RequirePermission(h.db, "bill:item:delete")
	pay := cauth.RequirePermission(h.db, "bill:payment:add")
	group.GET("", query, h.List)
	group.GET("/export", query, h.Export)
	group.GET("/import/template", query, h.ImportTemplate)
	group.POST("/import", add, h.ImportItems)
	group.POST("", add, h.Create)
	group.PUT("/:id", edit, h.Update)
	group.PUT("/:id/status", edit, h.UpdateStatus)
	group.POST("/:id/pay", pay, h.Pay)
	group.DELETE("/:id", deletePerm, h.Delete)

	v1.GET("/bill/payments", query, h.Payments)
}

func (h *Handler) List(c *gin.Context) {
	query := QueryDTO{Status: c.Query("status"), Keyword: c.Query("keyword")}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Status, 16, "状态不合法") },
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
	) {
		return
	}
	var ok bool
	if query.FromDate, query.ToDate, ok = web.ParseDateRangeQuery(c); !ok {
		return
	}
	vo, err := h.svc.List(c.Request.Context(), query)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) Export(c *gin.Context) {
	query := QueryDTO{Status: c.Query("status"), Keyword: c.Query("keyword")}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Status, 16, "状态不合法") },
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
	) {
		return
	}
	headers, rows, err := h.svc.Export(c.Request.Context(), query)
	if err != nil {
		api.Fail(c, err)
		return
	}
	if err := export.WriteResponse(c, c.Query("format"), "bills", "周期账单", headers, rows); err != nil {
		api.Fail(c, err)
	}
}

func (h *Handler) Create(c *gin.Context) {
	var dto CreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateBill(c, dto.Name, dto.Category, dto.Amount, dto.Cycle, dto.NextDueDate,
		dto.RemindDays, dto.PaymentChannel, dto.Remark) {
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
	if !validateBill(c, dto.Name, dto.Category, dto.Amount, dto.Cycle, dto.NextDueDate,
		dto.RemindDays, dto.PaymentChannel, dto.Remark) {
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
	var dto StatusDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Status, "状态不能为空") },
		func() string { return web.MaxLen(dto.Status, 16, "状态不合法") },
	) {
		return
	}
	if err := h.svc.UpdateStatus(c.Request.Context(), id, dto.Status); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) Pay(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto PayDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string {
			if dto.Amount == nil {
				return "缴费金额不能为空"
			}
			return ""
		},
		func() string {
			if dto.Amount != nil && dto.Amount.LessThan(decimal.RequireFromString("0.01")) {
				return "缴费金额必须大于 0"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.PaymentChannel, 32, "缴费方式不合法") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	) {
		return
	}
	if err := h.svc.Pay(c.Request.Context(), id, dto); err != nil {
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

func (h *Handler) Payments(c *gin.Context) {
	query := PaymentQueryDTO{Keyword: c.Query("keyword")}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
	) {
		return
	}
	if raw := strings.TrimSpace(c.Query("billId")); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			web.FailParam(c, "参数 billId 格式不正确，期望类型 Long")
			return
		}
		id := api.ID(value)
		query.BillID = &id
	}
	var ok bool
	if query.FromDate, query.ToDate, ok = web.ParseDateRangeQuery(c); !ok {
		return
	}
	vo, err := h.svc.History(c.Request.Context(), query)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func validateBill(c *gin.Context, name, category string, amount *decimal.Decimal, cycle string,
	nextDue *api.Date, remindDays *int, channel, remark string) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(name, "账单名称不能为空") },
		func() string { return web.MaxLen(name, 100, "账单名称最多 100 个字符") },
		func() string { return web.MaxLen(category, 32, "账单分类不合法") },
		func() string {
			if amount != nil && amount.IsNegative() {
				return "金额不能为负数"
			}
			return ""
		},
		func() string { return web.MaxLen(cycle, 16, "周期不合法") },
		func() string {
			if nextDue == nil {
				return "下次到期日不能为空"
			}
			return ""
		},
		func() string {
			if remindDays == nil {
				return ""
			}
			if *remindDays < 0 {
				return "提醒天数不能为负数"
			}
			if *remindDays > 60 {
				return "提醒天数最多 60 天"
			}
			return ""
		},
		func() string { return web.MaxLen(channel, 32, "缴费方式不合法") },
		func() string { return web.MaxLen(remark, 500, "备注最多 500 个字符") },
	)
}

// ImportTemplate 输出账单导入模板。
func (h *Handler) ImportTemplate(c *gin.Context) {
	headers, sample := BuildImportTemplate()
	importer.WriteTemplate(c, c.Query("format"), "bill-import-template", "账单导入模板", headers, sample)
}

// ImportItems 批量导入周期账单。
func (h *Handler) ImportItems(c *gin.Context) {
	data, filename, ok := importer.ReadUpload(c)
	if !ok {
		return
	}
	res, err := h.svc.Import(c.Request.Context(), data, filename, c.PostForm("mode"), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, res)
}
