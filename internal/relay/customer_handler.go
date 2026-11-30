package relay

import (
	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
)

// ListCustomerProfiles 列出客户档案。
func (h *RevenueHandler) ListCustomerProfiles(c *gin.Context) {
	rows, err := h.svc.Profiles(c.Request.Context(), cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, rows)
}

// CreateCustomerProfile 新建客户档案。
func (h *RevenueHandler) CreateCustomerProfile(c *gin.Context) {
	h.saveCustomerProfile(c, 0)
}

// UpdateCustomerProfile 更新客户档案。
func (h *RevenueHandler) UpdateCustomerProfile(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	h.saveCustomerProfile(c, id)
}

func (h *RevenueHandler) saveCustomerProfile(c *gin.Context, id int64) {
	var dto CustomerProfileDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	saved, err := h.svc.SaveProfile(c.Request.Context(), id, dto, cauth.SessionFrom(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(saved))
}

// DeleteCustomerProfile 删除客户档案。
func (h *RevenueHandler) DeleteCustomerProfile(c *gin.Context) {
	id, ok := web.ParsePathID(c, "id")
	if !ok {
		return
	}
	if err := h.svc.DeleteProfile(c.Request.Context(), id, cauth.SessionFrom(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}
