package relay

import (
	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SyncHandler struct {
	db  *gorm.DB
	svc *SyncService
}

func NewSyncHandler(db *gorm.DB, svc *SyncService) *SyncHandler {
	return &SyncHandler{db: db, svc: svc}
}

func (h *SyncHandler) RegisterRoutes(v1 *gin.RouterGroup) {
	syncPerm := cauth.RequirePermission(h.db, "relay:sync:run")
	v1.POST("/relay/revenues/sync", syncPerm, h.SyncRevenues)
	v1.POST("/relay/checkins/sync", syncPerm, h.SyncCheckins)
	v1.POST("/relay/sync", syncPerm, h.SyncAll)
}

func (h *SyncHandler) SyncRevenues(c *gin.Context) {
	res, err := h.svc.SyncRevenues(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, res)
}

func (h *SyncHandler) SyncCheckins(c *gin.Context) {
	res, err := h.svc.SyncCheckins(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, res)
}

func (h *SyncHandler) SyncAll(c *gin.Context) {
	res, err := h.svc.SyncAll(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, res)
}
