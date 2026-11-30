package auth

import (
	"time"

	"fms-go/internal/common/api"
)

type LoginDTO struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type SwitchTenantDTO struct {
	TenantID *api.ID `json:"tenantId"`
}

type PasswordChangeDTO struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
}

// ProfileUpdateDTO 只允许改昵称；账号、邮箱等标识不做自助修改。
type ProfileUpdateDTO struct {
	Nickname string `json:"nickname"`
}

type EmailCodeDTO struct {
	Email string `json:"email"`
}

type RegisterDTO struct {
	Email      string  `json:"email"`
	Code       string  `json:"code"`
	Username   string  `json:"username"`
	Password   string  `json:"password"`
	Nickname   *string `json:"nickname"`
	InviteCode *string `json:"inviteCode"`
}

type ResetPasswordDTO struct {
	Email       string `json:"email"`
	Code        string `json:"code"`
	NewPassword string `json:"newPassword"`
}

type TenantVO struct {
	TenantID   api.ID   `json:"tenantId"`
	TenantCode string   `json:"tenantCode"`
	TenantName string   `json:"tenantName"`
	Roles      []string `json:"roles"`
}

type LoginVO struct {
	Token            string     `json:"token"`
	UserID           api.ID     `json:"userId"`
	Nickname         string     `json:"nickname"`
	TenantID         *api.ID    `json:"tenantId"`
	TenantName       *string    `json:"tenantName"`
	Roles            []string   `json:"roles"`
	Permissions      []string   `json:"permissions"`
	NeedSelectTenant bool       `json:"needSelectTenant"`
	Tenants          []TenantVO `json:"tenants"`
}

type CurrentUserVO struct {
	UserID        api.ID   `json:"userId"`
	Username      string   `json:"username"`
	Nickname      string   `json:"nickname"`
	PlatformAdmin bool     `json:"platformAdmin"`
	TenantID      *api.ID  `json:"tenantId"`
	TenantName    *string  `json:"tenantName"`
	Roles         []string `json:"roles"`
	Permissions   []string `json:"permissions"`
}

type userAuthRow struct {
	ID              int64  `gorm:"column:id"`
	Username        string `gorm:"column:username"`
	Password        string `gorm:"column:password"`
	Nickname        string `gorm:"column:nickname"`
	Status          int8   `gorm:"column:status"`
	IsPlatformAdmin int8   `gorm:"column:is_platform_admin"`
}

type membershipRow struct {
	TenantID     int64      `gorm:"column:tenant_id"`
	TenantCode   string     `gorm:"column:tenant_code"`
	TenantName   string     `gorm:"column:tenant_name"`
	MemberStatus int8       `gorm:"column:member_status"`
	TenantStatus int8       `gorm:"column:tenant_status"`
	ExpireTime   *time.Time `gorm:"column:expire_time"`
}
