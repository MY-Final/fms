package medical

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
	members  *MemberService
	visits   *VisitService
	expenses *ExpenseService
	body     *BodyService
}

func NewHandler(db *gorm.DB, members *MemberService, visits *VisitService, expenses *ExpenseService, body *BodyService) *Handler {
	return &Handler{db: db, members: members, visits: visits, expenses: expenses, body: body}
}

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	members := v1.Group("/medical/members")
	members.GET("", cauth.RequirePermission(h.db, "medical:member:query"), h.ListMembers)
	members.POST("", cauth.RequirePermission(h.db, "medical:member:add"), h.CreateMember)
	members.PUT("/:id", cauth.RequirePermission(h.db, "medical:member:edit"), h.UpdateMember)
	members.DELETE("/:id", cauth.RequirePermission(h.db, "medical:member:delete"), h.DeleteMember)

	visits := v1.Group("/medical/visits")
	visitQuery := cauth.RequirePermission(h.db, "medical:visit:query")
	visits.GET("", visitQuery, h.PageVisits)
	visits.GET("/stats", visitQuery, h.VisitStats)
	visits.GET("/export", visitQuery, h.ExportVisits)
	visits.GET("/import/template", visitQuery, h.ImportTemplate)
	visits.POST("/import", cauth.RequirePermission(h.db, "medical:visit:add"), h.ImportItems)
	visits.POST("", cauth.RequirePermission(h.db, "medical:visit:add"), h.CreateVisit)
	visits.PUT("/:id", cauth.RequirePermission(h.db, "medical:visit:edit"), h.UpdateVisit)
	visits.DELETE("/:id", cauth.RequirePermission(h.db, "medical:visit:delete"), h.DeleteVisit)

	expenses := v1.Group("/medical/expenses")
	expenses.GET("", cauth.RequirePermission(h.db, "medical:expense:query"), h.ListExpenses)
	expenses.POST("", cauth.RequirePermission(h.db, "medical:expense:add"), h.CreateExpense)
	expenses.DELETE("/:id", cauth.RequirePermission(h.db, "medical:expense:delete"), h.DeleteExpense)

	if h.body != nil {
		body := v1.Group("/medical/body")
		body.GET("/overview", cauth.RequirePermission(h.db, "medical:body:query"), h.BodyOverview)
		body.PUT("/goal", cauth.RequirePermission(h.db, "medical:body:edit"), h.UpsertBodyGoal)
		body.POST("/logs", cauth.RequirePermission(h.db, "medical:body:add"), h.CreateBodyLog)
		body.DELETE("/logs/:id", cauth.RequirePermission(h.db, "medical:body:delete"), h.DeleteBodyLog)
	}
}

func (h *Handler) ListMembers(c *gin.Context) {
	vo, err := h.members.List(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) CreateMember(c *gin.Context) {
	var dto MemberCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateMember(c, dto) {
		return
	}
	id, err := h.members.Create(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) UpdateMember(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto MemberUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateMember(c, dto) {
		return
	}
	if err := h.members.Update(c.Request.Context(), id, dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) DeleteMember(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.members.Delete(c.Request.Context(), id); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) PageVisits(c *gin.Context) {
	page, ok := api.ParsePage(c)
	if !ok {
		return
	}
	query, ok := parseVisitQuery(c)
	if !ok {
		return
	}
	res, err := h.visits.Page(c.Request.Context(), page, query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, res)
}

func (h *Handler) VisitStats(c *gin.Context) {
	vo, err := h.visits.Stats(c.Request.Context(), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) ExportVisits(c *gin.Context) {
	query, ok := parseVisitQuery(c)
	if !ok {
		return
	}
	headers, rows, err := h.visits.Export(c.Request.Context(), query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	if err := export.WriteResponse(c, c.Query("format"), "medical-visits", "就诊记录", headers, rows); err != nil {
		api.Fail(c, err)
	}
}

func (h *Handler) CreateVisit(c *gin.Context) {
	var dto VisitCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateVisit(c, dto) {
		return
	}
	id, err := h.visits.Create(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) UpdateVisit(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	var dto VisitUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateVisit(c, dto) {
		return
	}
	if err := h.visits.Update(c.Request.Context(), id, dto, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) DeleteVisit(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.visits.Delete(c.Request.Context(), id, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ListExpenses(c *gin.Context) {
	var visitID, memberID *int64
	if raw := strings.TrimSpace(c.Query("visitId")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			web.FailParam(c, "visitId 参数不合法")
			return
		}
		visitID = &v
	}
	if raw := strings.TrimSpace(c.Query("memberId")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			web.FailParam(c, "memberId 参数不合法")
			return
		}
		memberID = &v
	}
	vo, err := h.expenses.List(c.Request.Context(), visitID, memberID)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) CreateExpense(c *gin.Context) {
	var dto ExpenseCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string {
			if dto.MemberID == nil || *dto.MemberID <= 0 {
				return "请选择就诊人"
			}
			return ""
		},
		func() string { return web.Required(dto.ItemName, "请输入消费项目名称") },
		func() string { return web.MaxLen(dto.ItemName, 128, "消费项目名称最多 128 个字符") },
		func() string {
			if dto.Amount == nil || dto.Amount.LessThan(decimal.Zero) {
				return "金额不能为负数"
			}
			return ""
		},
		func() string {
			if dto.PaidDate == nil || dto.PaidDate.IsZero() {
				return "请选择发生日期"
			}
			return ""
		},
	) {
		return
	}
	id, err := h.expenses.Create(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) DeleteExpense(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.expenses.Delete(c.Request.Context(), id); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func validateMember(c *gin.Context, dto MemberCreateDTO) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Name, "请输入成员姓名") },
		func() string { return web.MaxLen(dto.Name, 64, "成员姓名最多 64 个字符") },
		func() string { return web.MaxLen(dto.Allergies, 500, "过敏史最多 500 个字符") },
		func() string { return web.MaxLen(dto.ChronicConditions, 500, "基础病最多 500 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	)
}

func validateVisit(c *gin.Context, dto VisitCreateDTO) bool {
	return web.Validate(web.Failer(c),
		func() string {
			if dto.MemberID == nil || *dto.MemberID <= 0 {
				return "请选择就诊人"
			}
			return ""
		},
		func() string {
			if dto.VisitDate == nil || dto.VisitDate.IsZero() {
				return "请选择就诊日期"
			}
			return ""
		},
		func() string { return web.Required(dto.Hospital, "请输入医院名称") },
		func() string { return web.MaxLen(dto.Hospital, 128, "医院名称最多 128 个字符") },
		func() string { return web.MaxLen(dto.Department, 64, "科室最多 64 个字符") },
		func() string { return web.MaxLen(dto.Doctor, 64, "医生最多 64 个字符") },
		func() string { return web.MaxLen(dto.Diagnosis, 500, "诊断摘要最多 500 个字符") },
		func() string { return web.MaxLen(dto.TreatmentSummary, 1000, "医嘱摘要最多 1000 个字符") },
		func() string { return web.MaxLen(dto.Remark, 500, "备注最多 500 个字符") },
	)
}

func parseVisitQuery(c *gin.Context) (VisitQueryDTO, bool) {
	query := VisitQueryDTO{
		VisitType:       c.Query("visitType"),
		ReimburseStatus: c.Query("reimburseStatus"),
		Keyword:         c.Query("keyword"),
	}
	if raw := strings.TrimSpace(c.Query("memberId")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			web.FailParam(c, "memberId 参数不合法")
			return query, false
		}
		id := api.ID(v)
		query.MemberID = &id
	}
	if raw := strings.TrimSpace(c.Query("fromDate")); raw != "" {
		var d api.Date
		if err := d.UnmarshalJSON([]byte(`"` + raw + `"`)); err != nil {
			web.FailParam(c, "fromDate 日期格式错误")
			return query, false
		}
		query.FromDate = &d
	}
	if raw := strings.TrimSpace(c.Query("toDate")); raw != "" {
		var d api.Date
		if err := d.UnmarshalJSON([]byte(`"` + raw + `"`)); err != nil {
			web.FailParam(c, "toDate 日期格式错误")
			return query, false
		}
		query.ToDate = &d
	}
	return query, true
}

func (h *Handler) BodyOverview(c *gin.Context) {
	raw := strings.TrimSpace(c.Query("memberId"))
	memberID, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || memberID <= 0 {
		web.FailParam(c, "memberId 参数不合法")
		return
	}
	vo, err := h.body.Overview(c.Request.Context(), memberID)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) UpsertBodyGoal(c *gin.Context) {
	var dto BodyGoalDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string {
			if dto.MemberID == nil || *dto.MemberID <= 0 {
				return "请选择成员"
			}
			return ""
		},
		func() string {
			if dto.HeightCM != nil && (dto.HeightCM.LessThanOrEqual(decimal.Zero) || dto.HeightCM.GreaterThan(decimal.NewFromInt(300))) {
				return "身高范围应在 1~300 cm"
			}
			return ""
		},
		func() string {
			if dto.TargetWeightKG != nil && (dto.TargetWeightKG.LessThanOrEqual(decimal.Zero) || dto.TargetWeightKG.GreaterThan(decimal.NewFromInt(500))) {
				return "目标体重范围应在 1~500 kg"
			}
			return ""
		},
	) {
		return
	}
	if err := h.body.UpsertGoal(c.Request.Context(), dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) CreateBodyLog(c *gin.Context) {
	var dto BodyLogCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string {
			if dto.MemberID == nil || *dto.MemberID <= 0 {
				return "请选择成员"
			}
			return ""
		},
		func() string {
			if dto.RecordDate == nil || dto.RecordDate.IsZero() {
				return "请选择记录日期"
			}
			return ""
		},
		func() string {
			if dto.WeightKG == nil || dto.WeightKG.LessThanOrEqual(decimal.Zero) || dto.WeightKG.GreaterThan(decimal.NewFromInt(500)) {
				return "请输入有效体重 (kg)"
			}
			return ""
		},
	) {
		return
	}
	id, err := h.body.CreateLog(c.Request.Context(), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) DeleteBodyLog(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.body.DeleteLog(c.Request.Context(), id); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

// ImportTemplate 输出就诊记录导入模板。
func (h *Handler) ImportTemplate(c *gin.Context) {
	headers, sample := BuildVisitImportTemplate()
	importer.WriteTemplate(c, c.Query("format"), "medical-visit-import-template", "就诊记录导入模板", headers, sample)
}

// ImportItems 批量导入就诊记录。
func (h *Handler) ImportItems(c *gin.Context) {
	data, filename, ok := importer.ReadUpload(c)
	if !ok {
		return
	}
	res, err := h.visits.ImportVisits(c.Request.Context(), data, filename, c.PostForm("mode"), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, res)
}
