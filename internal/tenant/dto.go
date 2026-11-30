package tenant

import "fms-go/internal/common/api"

type MemberAddDTO struct {
	Username         string   `json:"username"`
	NicknameInTenant *string  `json:"nicknameInTenant"`
	RoleIDs          []api.ID `json:"roleIds"`
}

type MemberRolesDTO struct {
	RoleIDs []api.ID `json:"roleIds"`
}

type RoleCreateDTO struct {
	RoleCode      string   `json:"roleCode"`
	RoleName      string   `json:"roleName"`
	DataScope     *string  `json:"dataScope"`
	PermissionIDs []api.ID `json:"permissionIds"`
}

type RoleUpdateDTO struct {
	RoleName      string   `json:"roleName"`
	DataScope     *string  `json:"dataScope"`
	PermissionIDs []api.ID `json:"permissionIds"`
}

type InviteCreateDTO struct {
	RoleID     *api.ID `json:"roleId"`
	ExpireDays *int    `json:"expireDays"`
	MaxUses    *int    `json:"maxUses"`
}

// TenantInfoUpdateDTO 空间重命名；只开放名称，编码与所有者不做自助修改。
type TenantInfoUpdateDTO struct {
	TenantName string `json:"tenantName"`
}

// TransferOwnerDTO 转让空间所有权。
type TransferOwnerDTO struct {
	UserID *api.ID `json:"userId"`
}

type InviteVO struct {
	ID         api.ID   `json:"id"`
	InviteCode string   `json:"inviteCode"`
	RoleID     api.ID   `json:"roleId"`
	RoleName   *string  `json:"roleName"`
	MaxUses    int      `json:"maxUses"`
	UsedCount  int      `json:"usedCount"`
	ExpireTime api.Time `json:"expireTime"`
	Status     int8     `json:"status"`
}

type InvitePreviewVO struct {
	TenantName *string  `json:"tenantName"`
	RoleName   *string  `json:"roleName"`
	ExpireTime api.Time `json:"expireTime"`
}

type RoleBriefVO struct {
	RoleID   api.ID `json:"roleId"`
	RoleCode string `json:"roleCode"`
	RoleName string `json:"roleName"`
}

type MemberVO struct {
	UserID           api.ID        `json:"userId"`
	Username         string        `json:"username"`
	Nickname         string        `json:"nickname"`
	NicknameInTenant *string       `json:"nicknameInTenant"`
	Avatar           *string       `json:"avatar"`
	Status           int8          `json:"status"`
	JoinTime         api.Time      `json:"joinTime"`
	Roles            []RoleBriefVO `json:"roles"`
}

type PermissionVO struct {
	ID       api.ID `json:"id"`
	PermCode string `json:"permCode"`
	PermName string `json:"permName"`
	Module   string `json:"module"`
	PermType string `json:"permType"`
}

type RoleVO struct {
	ID              api.ID   `json:"id"`
	RoleCode        string   `json:"roleCode"`
	RoleName        string   `json:"roleName"`
	DataScope       string   `json:"dataScope"`
	System          bool     `json:"system"`
	Status          int8     `json:"status"`
	MemberCount     int64    `json:"memberCount"`
	PermissionIDs   []api.ID `json:"permissionIds"`
	PermissionCodes []string `json:"permissionCodes"`
}

type inviteTicket struct {
	InviteID int64
	TenantID int64
	RoleID   int64
}

// InviteTicket 暴露给注册流程使用，避免把内部结构泄漏出去。
type InviteTicket struct {
	InviteID int64
	TenantID int64
	RoleID   int64
}
