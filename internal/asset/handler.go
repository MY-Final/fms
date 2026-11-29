package asset

import (
	"io"
	"strconv"
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/export"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Handler struct {
	db          *gorm.DB
	items       *ItemService
	categories  *CategoryService
	locations   *LocationService
	attachments *AttachmentService
	uploads     *UploadService
}

func NewHandler(db *gorm.DB, items *ItemService, categories *CategoryService, locations *LocationService,
	attachments *AttachmentService, uploads *UploadService) *Handler {
	return &Handler{db: db, items: items, categories: categories, locations: locations,
		attachments: attachments, uploads: uploads}
}

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	itemQuery := cauth.RequirePermission(h.db, "asset:item:query")
	itemAdd := cauth.RequirePermission(h.db, "asset:item:add")
	itemEdit := cauth.RequirePermission(h.db, "asset:item:edit")
	itemDelete := cauth.RequirePermission(h.db, "asset:item:delete")
	logQuery := cauth.RequirePermission(h.db, "asset:log:query")
	categoryQuery := cauth.RequirePermission(h.db, "asset:category:query")
	categoryAdd := cauth.RequirePermission(h.db, "asset:category:add")
	categoryEdit := cauth.RequirePermission(h.db, "asset:category:edit")
	categoryDelete := cauth.RequirePermission(h.db, "asset:category:delete")
	locationQuery := cauth.RequirePermission(h.db, "asset:location:query")
	locationAdd := cauth.RequirePermission(h.db, "asset:location:add")
	locationEdit := cauth.RequirePermission(h.db, "asset:location:edit")
	locationDelete := cauth.RequirePermission(h.db, "asset:location:delete")
	attachmentQuery := cauth.RequirePermission(h.db, "asset:attachment:query")
	attachmentUpload := cauth.RequirePermission(h.db, "asset:attachment:upload")
	attachmentDelete := cauth.RequirePermission(h.db, "asset:attachment:delete")

	items := v1.Group("/asset/items")
	items.GET("", itemQuery, h.PageItems)
	items.GET("/stats", itemQuery, h.ItemStats)
	items.GET("/export", itemQuery, h.ExportItems)
	items.GET("/import/template", itemAdd, h.ImportTemplate)
	items.POST("/import", itemAdd, h.ImportItems)
	items.GET("/:id", itemQuery, h.ItemDetail)
	items.POST("", itemAdd, h.CreateItem)
	items.PUT("/:id", itemEdit, h.UpdateItem)
	items.PUT("/:id/status", itemEdit, h.UpdateItemStatus)
	items.DELETE("/:id", itemDelete, h.DeleteItem)
	items.GET("/:id/logs", logQuery, h.ItemLogs)

	categories := v1.Group("/asset/categories")
	categories.GET("/tree", categoryQuery, h.CategoryTree)
	categories.POST("", categoryAdd, h.CreateCategory)
	categories.PUT("/:id", categoryEdit, h.UpdateCategory)
	categories.DELETE("/:id", categoryDelete, h.DeleteCategory)

	locations := v1.Group("/asset/locations")
	locations.GET("/tree", locationQuery, h.LocationTree)
	locations.POST("", locationAdd, h.CreateLocation)
	locations.PUT("/:id", locationEdit, h.UpdateLocation)
	locations.DELETE("/:id", locationDelete, h.DeleteLocation)

	attachments := v1.Group("/asset/attachments")
	attachments.GET("", attachmentQuery, h.ListAttachments)
	attachments.POST("", attachmentUpload, h.UploadAttachment)
	attachments.DELETE("/:id", attachmentDelete, h.DeleteAttachment)

	uploads := v1.Group("/asset/attachments/uploads")
	uploads.POST("", attachmentUpload, h.InitUpload)
	uploads.GET("/:sessionId", attachmentUpload, h.UploadStatus)
	uploads.PUT("/:sessionId/parts/:partNumber", attachmentUpload, h.UploadPart)
	uploads.POST("/:sessionId/complete", attachmentUpload, h.CompleteUpload)
	uploads.DELETE("/:sessionId", attachmentUpload, h.AbortUpload)
}

func (h *Handler) PageItems(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query, ok := parseAssetQuery(c)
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

func (h *Handler) ItemDetail(c *gin.Context) {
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

func (h *Handler) ItemStats(c *gin.Context) {
	vo, err := h.items.Stats(c.Request.Context(), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) ExportItems(c *gin.Context) {
	query, ok := parseAssetQuery(c)
	if !ok {
		return
	}
	headers, rows, err := h.items.Export(c.Request.Context(), query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	if err := export.WriteResponse(c, c.Query("format"), "assets", "资产台账", headers, rows); err != nil {
		api.Fail(c, err)
	}
}

func (h *Handler) ImportTemplate(c *gin.Context) {
	headers, rows := BuildImportTemplate(c.Query("format"))
	if err := export.WriteResponse(c, c.Query("format"), "asset-import-template", "资产导入模板", headers, rows); err != nil {
		api.Fail(c, err)
	}
}

func (h *Handler) ImportItems(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		web.FailParam(c, "请选择要上传的 CSV 或 XLSX 文件")
		return
	}
	if fileHeader.Size > MaxImportBytes {
		web.FailParam(c, "导入文件不能超过 10MB")
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		api.Fail(c, err)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxImportBytes+1))
	if err != nil {
		api.Fail(c, err)
		return
	}
	res, err := h.items.Import(c.Request.Context(), data, fileHeader.Filename, c.PostForm("mode"), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, res)
}

func (h *Handler) CreateItem(c *gin.Context) {
	var dto AssetItemCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateAssetCreate(c, dto) {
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
	var dto AssetItemUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateAssetUpdate(c, dto) {
		return
	}
	if err := h.items.Update(c.Request.Context(), id, dto, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) UpdateItemStatus(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto AssetStatusUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Status, "状态不能为空") },
		func() string {
			if !validStatus(dto.Status) {
				return "资产状态不合法"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	) {
		return
	}
	if err := h.items.UpdateStatus(c.Request.Context(), id, dto, cauth.SessionFrom(c)); err != nil {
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

func (h *Handler) ItemLogs(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	logs, err := h.items.Logs(c.Request.Context(), id, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, logs)
}

func (h *Handler) CategoryTree(c *gin.Context) {
	vo, err := h.categories.Tree(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) CreateCategory(c *gin.Context) {
	var dto CategoryCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Name, "分类名称不能为空") },
		func() string { return web.MaxLen(dto.Name, 64, "分类名称最多 64 个字符") },
		func() string { return web.MaxLen(dto.Code, 32, "分类编码最多 32 个字符") },
		func() string { return web.MaxLen(dto.Icon, 64, "图标最多 64 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	) {
		return
	}
	id, err := h.categories.Create(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) UpdateCategory(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto CategoryUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateCategoryUpdate(c, dto) {
		return
	}
	if err := h.categories.Update(c.Request.Context(), id, dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) DeleteCategory(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.categories.Delete(c.Request.Context(), id); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) LocationTree(c *gin.Context) {
	vo, err := h.locations.Tree(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) CreateLocation(c *gin.Context) {
	var dto LocationCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Name, "位置名称不能为空") },
		func() string { return web.MaxLen(dto.Name, 64, "位置名称最多 64 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	) {
		return
	}
	id, err := h.locations.Create(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) UpdateLocation(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto LocationUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Name, "位置名称不能为空") },
		func() string { return web.MaxLen(dto.Name, 64, "位置名称最多 64 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	) {
		return
	}
	if err := h.locations.Update(c.Request.Context(), id, dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) DeleteLocation(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.locations.Delete(c.Request.Context(), id); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ListAttachments(c *gin.Context) {
	bizType := strings.TrimSpace(c.Query("bizType"))
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(bizType, "业务类型不能为空") },
		func() string { return web.MaxLen(bizType, 32, "业务类型最多 32 个字符") },
	) {
		return
	}
	rawBizID := strings.TrimSpace(c.Query("bizId"))
	if rawBizID == "" {
		web.FailParam(c, "业务ID不能为空")
		return
	}
	bizID, err := strconv.ParseInt(rawBizID, 10, 64)
	if err != nil {
		web.FailParam(c, "参数 bizId 格式不正确，期望类型 Long")
		return
	}
	vo, err := h.attachments.List(c.Request.Context(),
		AttachmentQueryDTO{BizType: bizType, BizID: api.ID(bizID)}, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) UploadAttachment(c *gin.Context) {
	bizType := c.PostForm("bizType")
	rawBizID := c.PostForm("bizId")
	if bizType == "" {
		web.FailParam(c, "业务类型不能为空")
		return
	}
	bizID, err := strconv.ParseInt(strings.TrimSpace(rawBizID), 10, 64)
	if err != nil {
		web.FailParam(c, "参数 bizId 格式不正确，期望类型 Long")
		return
	}
	header, err := c.FormFile("file")
	if err != nil {
		web.FailParam(c, "请选择要上传的文件")
		return
	}
	file, err := header.Open()
	if err != nil {
		web.FailParam(c, "请选择要上传的文件")
		return
	}
	defer file.Close()
	id, err := h.attachments.Upload(c.Request.Context(), bizType, bizID, file, header, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) DeleteAttachment(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.attachments.Delete(c.Request.Context(), id, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) InitUpload(c *gin.Context) {
	var dto UploadInitDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.BizType, "业务类型不能为空") },
		func() string { return web.MaxLen(dto.BizType, 32, "业务类型最多 32 个字符") },
		func() string {
			if dto.BizID == 0 {
				return "业务ID不能为空"
			}
			return ""
		},
		func() string { return web.Required(dto.FileName, "文件名不能为空") },
		func() string { return web.MaxLen(dto.FileName, 200, "文件名最多 200 个字符") },
		func() string {
			if dto.FileSize <= 0 {
				return "文件大小必须大于 0"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.ContentType, 100, "MIME 类型最多 100 个字符") },
		func() string { return web.Required(dto.FileMD5, "文件校验值不能为空") },
		func() string { return web.MD5(dto.FileMD5) },
	) {
		return
	}
	vo, err := h.uploads.Init(c.Request.Context(), dto, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) UploadStatus(c *gin.Context) {
	id, ok := web.ParsePathID(c, "sessionId")
	if !ok {
		return
	}
	vo, err := h.uploads.Status(c.Request.Context(), id, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) UploadPart(c *gin.Context) {
	sessionID, ok := web.ParsePathID(c, "sessionId")
	if !ok {
		return
	}
	partNumber, err := strconv.Atoi(c.Param("partNumber"))
	if err != nil {
		web.FailParam(c, "参数 partNumber 格式不正确，期望类型 int")
		return
	}
	header, err := c.FormFile("chunk")
	if err != nil {
		web.FailParam(c, "分片序号或大小不正确")
		return
	}
	file, err := header.Open()
	if err != nil {
		web.FailParam(c, "分片序号或大小不正确")
		return
	}
	defer file.Close()
	if err := h.uploads.UploadPart(c.Request.Context(), sessionID, partNumber, file, header,
		cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) CompleteUpload(c *gin.Context) {
	id, ok := web.ParsePathID(c, "sessionId")
	if !ok {
		return
	}
	attachmentID, err := h.uploads.Complete(c.Request.Context(), id, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(attachmentID))
}

func (h *Handler) AbortUpload(c *gin.Context) {
	id, ok := web.ParsePathID(c, "sessionId")
	if !ok {
		return
	}
	if err := h.uploads.Abort(c.Request.Context(), id, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func parseAssetQuery(c *gin.Context) (AssetItemQueryDTO, bool) {
	query := AssetItemQueryDTO{
		Keyword: c.Query("keyword"), Kind: c.Query("kind"), Status: c.Query("status"),
		SortBy: c.Query("sortBy"), SortOrder: c.Query("sortOrder"),
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.MaxLen(query.Keyword, 64, "关键词最多 64 个字符") },
		func() string { return web.MaxLen(query.SortBy, 32, "排序字段非法") },
	) {
		return query, false
	}
	if query.SortOrder != "" && !strings.EqualFold(query.SortOrder, "asc") &&
		!strings.EqualFold(query.SortOrder, "desc") {
		web.FailParam(c, "排序方向只能是 asc 或 desc")
		return query, false
	}
	if raw := strings.TrimSpace(c.Query("categoryId")); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			web.FailParam(c, "参数 categoryId 格式不正确，期望类型 Long")
			return query, false
		}
		id := api.ID(value)
		query.CategoryID = &id
	}
	if raw := strings.TrimSpace(c.Query("locationId")); raw != "" {
		value, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			web.FailParam(c, "参数 locationId 格式不正确，期望类型 Long")
			return query, false
		}
		id := api.ID(value)
		query.LocationID = &id
	}
	var ok bool
	if query.FromDate, query.ToDate, ok = web.ParseDateRangeQuery(c); !ok {
		return query, false
	}
	return query, true
}

func validateAssetCreate(c *gin.Context, dto AssetItemCreateDTO) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Name, "资产名称不能为空") },
		func() string { return web.MaxLen(dto.Name, 100, "资产名称最多 100 个字符") },
		func() string { return web.Required(dto.Kind, "资产类型不能为空") },
		func() string {
			if !validKind(dto.Kind) {
				return "资产类型只能是 DURABLE 或 CONSUMABLE"
			}
			return ""
		},
		func() string { return web.MaxLen(dto.Brand, 64, "品牌最多 64 个字符") },
		func() string { return web.MaxLen(dto.Model, 100, "型号最多 100 个字符") },
		func() string { return web.MaxLen(dto.Spec, 200, "规格最多 200 个字符") },
		func() string { return web.MaxLen(dto.Barcode, 64, "条码最多 64 个字符") },
		func() string { return web.MaxLen(dto.SN, 100, "序列号最多 100 个字符") },
		func() string { return web.MaxLen(dto.Unit, 16, "单位最多 16 个字符") },
		func() string { return decimalMin(dto.Quantity, "数量不能为负数") },
		func() string { return decimalMin(dto.WarnQuantity, "预警数量不能为负数") },
		func() string { return decimalMin(dto.PurchasePrice, "购入价不能为负数") },
		func() string { return decimalMin(dto.CurrentValue, "当前估值不能为负数") },
		func() string { return web.MaxLen(dto.Currency, 3, "币种最多 3 个字符") },
		func() string { return web.MaxLen(dto.PurchaseChannel, 64, "购买渠道最多 64 个字符") },
		func() string { return web.MaxLen(dto.Status, 16, "状态不合法") },
		func() string { return web.MaxLen(dto.Tags, 255, "标签最多 255 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	)
}

func validateAssetUpdate(c *gin.Context, dto AssetItemUpdateDTO) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Name, "资产名称不能为空") },
		func() string { return web.MaxLen(dto.Name, 100, "资产名称最多 100 个字符") },
		func() string { return web.MaxLen(dto.Brand, 64, "品牌最多 64 个字符") },
		func() string { return web.MaxLen(dto.Model, 100, "型号最多 100 个字符") },
		func() string { return web.MaxLen(dto.Spec, 200, "规格最多 200 个字符") },
		func() string { return web.MaxLen(dto.Barcode, 64, "条码最多 64 个字符") },
		func() string { return web.MaxLen(dto.SN, 100, "序列号最多 100 个字符") },
		func() string { return web.MaxLen(dto.Unit, 16, "单位最多 16 个字符") },
		func() string { return decimalMin(dto.Quantity, "数量不能为负数") },
		func() string { return decimalMin(dto.WarnQuantity, "预警数量不能为负数") },
		func() string { return decimalMin(dto.PurchasePrice, "购入价不能为负数") },
		func() string { return decimalMin(dto.CurrentValue, "当前估值不能为负数") },
		func() string { return web.MaxLen(dto.Currency, 3, "币种最多 3 个字符") },
		func() string { return web.MaxLen(dto.PurchaseChannel, 64, "购买渠道最多 64 个字符") },
		func() string { return web.MaxLen(dto.Status, 16, "状态不合法") },
		func() string { return web.MaxLen(dto.Tags, 255, "标签最多 255 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	)
}

func validateCategoryUpdate(c *gin.Context, dto CategoryUpdateDTO) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Name, "分类名称不能为空") },
		func() string { return web.MaxLen(dto.Name, 64, "分类名称最多 64 个字符") },
		func() string { return web.MaxLen(dto.Code, 32, "分类编码最多 32 个字符") },
		func() string { return web.MaxLen(dto.Icon, 64, "图标最多 64 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	)
}

func decimalMin(value *decimal.Decimal, message string) string {
	if value != nil && value.IsNegative() {
		return message
	}
	return ""
}
