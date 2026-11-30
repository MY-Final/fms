package shopping

import (
	"strconv"
	"strings"

	"fms-go/internal/common/api"
	"fms-go/internal/common/importer"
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
	group := v1.Group("/shopping/items")
	query := cauth.RequirePermission(h.db, "shopping:item:query")
	add := cauth.RequirePermission(h.db, "shopping:item:add")
	edit := cauth.RequirePermission(h.db, "shopping:item:edit")
	deletePerm := cauth.RequirePermission(h.db, "shopping:item:delete")
	stockIn := cauth.RequirePermission(h.db, "shopping:item:edit", "asset:item:edit")
	group.GET("", query, h.List)
	group.GET("/suggestions", query, h.Suggestions)
	group.GET("/import/template", query, h.ImportTemplate)
	group.POST("/import", add, h.ImportItems)
	group.POST("", add, h.Create)
	group.PUT("/:id", edit, h.Update)
	group.PUT("/:id/status", edit, h.UpdateStatus)
	group.POST("/:id/stock-in", stockIn, h.StockIn)
	group.DELETE("/:id", deletePerm, h.Delete)
}

func (h *Handler) List(c *gin.Context) {
	query := QueryDTO{Status: c.Query("status"), Keyword: c.Query("keyword")}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Status, 16, "状态不合法") },
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
	) {
		return
	}
	if raw := strings.TrimSpace(c.Query("categoryId")); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			web.FailParam(c, "参数 categoryId 格式不正确，期望类型 Long")
			return
		}
		id := api.ID(value)
		query.CategoryID = &id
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

func (h *Handler) Suggestions(c *gin.Context) {
	vo, err := h.svc.Suggestions(c.Request.Context(), cauth.SessionFrom(c))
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
		func() string { return web.Required(dto.Name, "物品名称不能为空") },
		func() string { return web.MaxLen(dto.Name, 100, "物品名称最多 100 个字符") },
		func() string { return quantityValid(dto.Quantity) },
		func() string { return web.MaxLen(dto.Unit, 16, "单位最多 16 个字符") },
		func() string { return web.MaxLen(dto.Source, 16, "来源不合法") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	) {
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
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Name, "物品名称不能为空") },
		func() string { return web.MaxLen(dto.Name, 100, "物品名称最多 100 个字符") },
		func() string { return quantityValid(dto.Quantity) },
		func() string { return web.MaxLen(dto.Unit, 16, "单位最多 16 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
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

func (h *Handler) StockIn(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto StockInDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string {
			if dto.Quantity == nil {
				return "入库数量不能为空"
			}
			return ""
		},
		func() string {
			if dto.Quantity != nil && dto.Quantity.LessThan(decimal.RequireFromString("0.001")) {
				return "入库数量必须大于 0"
			}
			return ""
		},
		func() string {
			if dto.UnitPrice != nil && dto.UnitPrice.IsNegative() {
				return "单价不能为负数"
			}
			return ""
		},
	) {
		return
	}
	if err := h.svc.StockIn(c.Request.Context(), id, *dto.Quantity, dto.UnitPrice, cauth.SessionFrom(c)); err != nil {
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

func quantityValid(value *decimal.Decimal) string {
	if value != nil && value.LessThan(decimal.RequireFromString("0.001")) {
		return "数量必须大于 0"
	}
	return ""
}

// ImportTemplate 输出购物清单导入模板。
func (h *Handler) ImportTemplate(c *gin.Context) {
	headers, sample := BuildImportTemplate()
	importer.WriteTemplate(c, c.Query("format"), "shopping-import-template", "购物清单导入模板", headers, sample)
}

// ImportItems 批量导入购物清单。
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
