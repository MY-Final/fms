package tenant

import (
	"context"
	"crypto/rand"
	"math/big"
	"time"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

const inviteCodeChars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// InviteService 邀请管理 + 邀请注册/加入。
type InviteService struct {
	db *gorm.DB
}

func NewInviteService(db *gorm.DB) *InviteService { return &InviteService{db: db} }

func (s *InviteService) Create(ctx context.Context, tenantID int64, dto InviteCreateDTO) (string, error) {
	if dto.RoleID == nil || *dto.RoleID == 0 {
		return "", appErrors.NewMsg(appErrors.ParamError, "请选择邀请角色")
	}
	var role model.SysRole
	if err := s.db.WithContext(ctx).Where("id = ? AND tenant_id = ? AND status = 1", int64(*dto.RoleID), tenantID).
		Limit(1).Find(&role).Error; err != nil {
		return "", err
	}
	if role.ID == 0 {
		return "", appErrors.New(appErrors.RoleNotFound)
	}
	if role.RoleCode == "OWNER" {
		return "", appErrors.NewMsg(appErrors.OwnerProtected, "不能邀请为所有者")
	}
	expireDays := 7
	if dto.ExpireDays != nil {
		expireDays = *dto.ExpireDays
	}
	if expireDays < 1 || expireDays > 30 {
		return "", appErrors.NewMsg(appErrors.ParamError, "有效期应为 1-30 天")
	}
	maxUses := 1
	if dto.MaxUses != nil {
		maxUses = *dto.MaxUses
	}
	if maxUses < 1 || maxUses > 100 {
		return "", appErrors.NewMsg(appErrors.ParamError, "使用次数应为 1-100 次")
	}
	code, err := s.uniqueCode(ctx)
	if err != nil {
		return "", err
	}
	invite := model.SysTenantInvite{
		TenantID:   tenantID,
		InviteCode: code,
		RoleID:     role.ID,
		MaxUses:    maxUses,
		UsedCount:  0,
		ExpireTime: time.Now().AddDate(0, 0, expireDays),
		Status:     1,
	}
	if err := s.db.WithContext(ctx).Create(&invite).Error; err != nil {
		return "", err
	}
	return code, nil
}

func (s *InviteService) List(ctx context.Context, tenantID int64) ([]InviteVO, error) {
	var invites []model.SysTenantInvite
	if err := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID).
		Order("create_time DESC").Find(&invites).Error; err != nil {
		return nil, err
	}
	if len(invites) == 0 {
		return []InviteVO{}, nil
	}
	roleIDs := make([]int64, 0, len(invites))
	for _, invite := range invites {
		roleIDs = append(roleIDs, invite.RoleID)
	}
	var roles []model.SysRole
	if err := s.db.WithContext(ctx).Where("id IN ?", roleIDs).Find(&roles).Error; err != nil {
		return nil, err
	}
	roleNames := map[int64]string{}
	for _, role := range roles {
		roleNames[role.ID] = role.RoleName
	}
	out := make([]InviteVO, 0, len(invites))
	for _, invite := range invites {
		var name *string
		if v, ok := roleNames[invite.RoleID]; ok {
			name = &v
		}
		out = append(out, InviteVO{
			ID:         apiID(invite.ID),
			InviteCode: invite.InviteCode,
			RoleID:     apiID(invite.RoleID),
			RoleName:   name,
			MaxUses:    invite.MaxUses,
			UsedCount:  invite.UsedCount,
			ExpireTime: apiTime(invite.ExpireTime),
			Status:     invite.Status,
		})
	}
	return out, nil
}

func (s *InviteService) Revoke(ctx context.Context, tenantID, inviteID int64) error {
	result := s.db.WithContext(ctx).Model(&model.SysTenantInvite{}).
		Where("id = ? AND tenant_id = ?", inviteID, tenantID).Update("status", 0)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.InviteNotFound)
	}
	return nil
}

func (s *InviteService) Preview(ctx context.Context, code string) (InvitePreviewVO, error) {
	invite, err := s.requireValid(ctx, code)
	if err != nil {
		return InvitePreviewVO{}, err
	}
	var tenant model.SysTenant
	_ = s.db.WithContext(ctx).Where("id = ?", invite.TenantID).Limit(1).Find(&tenant).Error
	var role model.SysRole
	_ = s.db.WithContext(ctx).Where("id = ?", invite.RoleID).Limit(1).Find(&role).Error
	var tenantName, roleName *string
	if tenant.ID != 0 {
		tenantName = &tenant.TenantName
	}
	if role.ID != 0 {
		roleName = &role.RoleName
	}
	return InvitePreviewVO{TenantName: tenantName, RoleName: roleName, ExpireTime: apiTime(invite.ExpireTime)}, nil
}

// Accept 已登录账号凭邀请码加入租户。
func (s *InviteService) Accept(ctx context.Context, userID int64, code string) error {
	if userID == 0 {
		return appErrors.New(appErrors.Unauthorized)
	}
	invite, err := s.requireValid(ctx, code)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing model.SysUserTenant
		if err := tx.Where("tenant_id = ? AND user_id = ?", invite.TenantID, userID).
			Limit(1).Find(&existing).Error; err != nil {
			return err
		}
		if existing.ID != 0 && existing.Status == 1 {
			return appErrors.New(appErrors.MemberExists)
		}
		if existing.ID == 0 {
			membership := model.SysUserTenant{
				TenantID: invite.TenantID,
				UserID:   userID,
				Status:   1,
				JoinTime: time.Now(),
			}
			if err := tx.Create(&membership).Error; err != nil {
				return err
			}
		} else if err := tx.Model(&model.SysUserTenant{}).Where("id = ?", existing.ID).
			Update("status", 1).Error; err != nil {
			return err
		}
		relation := model.SysUserTenantRole{TenantID: invite.TenantID, UserID: userID, RoleID: invite.RoleID}
		if err := tx.Create(&relation).Error; err != nil {
			return err
		}
		return consumeInvite(tx, invite.ID)
	})
}

// ValidateForRegister 只校验邀请，不消耗名额。
func (s *InviteService) ValidateForRegister(ctx context.Context, code string) (InviteTicket, error) {
	invite, err := s.requireValid(ctx, code)
	if err != nil {
		return InviteTicket{}, err
	}
	return InviteTicket{InviteID: invite.ID, TenantID: invite.TenantID, RoleID: invite.RoleID}, nil
}

func (s *InviteService) Consume(ctx context.Context, ticket InviteTicket) error {
	return consumeInvite(s.db.WithContext(ctx), ticket.InviteID)
}

// ConsumeTx 在注册事务内原子消耗邀请名额。
func (s *InviteService) ConsumeTx(tx *gorm.DB, ticket InviteTicket) error {
	return consumeInvite(tx, ticket.InviteID)
}

func consumeInvite(tx *gorm.DB, inviteID int64) error {
	result := tx.Model(&model.SysTenantInvite{}).
		Where("id = ? AND used_count < max_uses", inviteID).
		UpdateColumn("used_count", gorm.Expr("used_count + 1"))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.New(appErrors.InviteUsedUp)
	}
	return nil
}

func (s *InviteService) requireValid(ctx context.Context, code string) (model.SysTenantInvite, error) {
	code = trim(code)
	var invite model.SysTenantInvite
	if err := s.db.WithContext(ctx).Where("invite_code = ?", code).Limit(1).Find(&invite).Error; err != nil {
		return invite, err
	}
	if invite.ID == 0 || invite.Status != 1 {
		return invite, appErrors.New(appErrors.InviteNotFound)
	}
	if invite.ExpireTime.Before(time.Now()) {
		return invite, appErrors.New(appErrors.InviteExpired)
	}
	if invite.UsedCount >= invite.MaxUses {
		return invite, appErrors.New(appErrors.InviteUsedUp)
	}
	var role model.SysRole
	if err := s.db.WithContext(ctx).Where("id = ? AND tenant_id = ? AND status = 1", invite.RoleID, invite.TenantID).
		Limit(1).Find(&role).Error; err != nil {
		return invite, err
	}
	if role.ID == 0 {
		return invite, appErrors.New(appErrors.InviteNotFound)
	}
	return invite, nil
}

func (s *InviteService) uniqueCode(ctx context.Context) (string, error) {
	for attempt := 0; attempt < 5; attempt++ {
		code, err := randomInviteCode(12)
		if err != nil {
			return "", err
		}
		var count int64
		if err := s.db.WithContext(ctx).Model(&model.SysTenantInvite{}).
			Where("invite_code = ?", code).Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return code, nil
		}
	}
	return "", appErrors.NewMsg(appErrors.SystemError, "邀请码生成失败，请重试")
}

func randomInviteCode(length int) (string, error) {
	buf := make([]byte, length)
	for i := range buf {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(inviteCodeChars))))
		if err != nil {
			return "", err
		}
		buf[i] = inviteCodeChars[n.Int64()]
	}
	return string(buf), nil
}
