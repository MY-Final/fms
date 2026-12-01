package relay

import (
	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
)

// Profit 返回现金口径与消耗口径的利润对比。
func (h *RevenueHandler) Profit(c *gin.Context) {
	var query ProfitQueryDTO
	var ok bool
	if query.FromDate, ok = web.ParseDateQuery(c, "fromDate"); !ok {
		return
	}
	if query.ToDate, ok = web.ParseDateQuery(c, "toDate"); !ok {
		return
	}
	result, err := h.svc.Profit(c.Request.Context(), query, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, result)
}
