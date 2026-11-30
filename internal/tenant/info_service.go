package tenant

import (
	"context"
	"strings"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

// InfoService 负责空间（租户）自身的基础信息维护。
type InfoService struct {
	db *gorm.DB
}

func NewInfoService(db *gorm.DB) *InfoService { return &InfoService{db: db} }

// Rename 修改空间名称。sys_tenant 不在租户注入范围内，这里显式按 ID 过滤。
func (s *InfoService) Rename(ctx context.Context, tenantID int64, name string) error {
	if tenantID <= 0 {
		return appErrors.New(appErrors.TenantNotJoined)
	}
	result := s.db.WithContext(ctx).Model(&model.SysTenant{}).
		Where("id = ? AND deleted = 0", tenantID).
		Update("tenant_name", strings.TrimSpace(name))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.TenantNotFound)
	}
	return nil
}
