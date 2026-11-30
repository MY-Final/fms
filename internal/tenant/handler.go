package tenant

import (
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/web"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db        *gorm.DB
	members   *MemberService
	roles     *RoleService
	invites   *InviteService
	info      *InfoService
	lifecycle *LifecycleService
	store     *cauth.Store
}

func NewHandler(db *gorm.DB, members *MemberService, roles *RoleService, invites *InviteService,
	info *InfoService, lifecycle *LifecycleService, store *cauth.Store) *Handler {
	return &Handler{db: db, members: members, roles: roles, invites: invites,
		info: info, lifecycle: lifecycle, store: store}
}

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	tenant := v1.Group("/tenant")
	memberQuery := cauth.RequirePermission(h.db, "system:member:query")
	memberAdd := cauth.RequirePermission(h.db, "system:member:add")
	memberEdit := cauth.RequirePermission(h.db, "system:member:edit")
	memberDelete := cauth.RequirePermission(h.db, "system:member:delete")
	roleQuery := cauth.RequirePermission(h.db, "system:role:query")
	roleAdd := cauth.RequirePermission(h.db, "system:role:add")
	roleEdit := cauth.RequirePermission(h.db, "system:role:edit")
	roleDelete := cauth.RequirePermission(h.db, "system:role:delete")
	tenantEdit := cauth.RequirePermission(h.db, "system:tenant:edit")

	tenant.PUT("/info", tenantEdit, h.UpdateTenantInfo)
	tenant.PUT("/owner", tenantEdit, h.TransferOwner)
	tenant.DELETE("/members/me", h.LeaveTenant)

	tenant.GET("/members", memberQuery, h.ListMembers)
	tenant.POST("/members", memberAdd, h.AddMember)
	tenant.PUT("/members/:userId/roles", memberEdit, h.UpdateMemberRoles)
	tenant.DELETE("/members/:userId", memberDelete, h.RemoveMember)

	tenant.GET("/roles", roleQuery, h.ListRoles)
	tenant.POST("/roles", roleAdd, h.CreateRole)
	tenant.PUT("/roles/:roleId", roleEdit, h.UpdateRole)
	tenant.DELETE("/roles/:roleId", roleDelete, h.DeleteRole)
	tenant.GET("/permissions", roleQuery, h.ListPermissions)

	tenant.POST("/invites", memberAdd, h.CreateInvite)
	tenant.GET("/invites", memberQuery, h.ListInvites)
	tenant.DELETE("/invites/:inviteId", memberDelete, h.RevokeInvite)
}

// TransferOwner 转让空间所有权给指定成员。
func (h *Handler) TransferOwner(c *gin.Context) {
	var dto TransferOwnerDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if dto.UserID == nil || *dto.UserID <= 0 {
		web.FailParam(c, "请选择要转让的成员")
		return
	}
	session := cauth.SessionFrom(c)
	if session == nil {
		api.Fail(c, appErrors.New(appErrors.Unauthorized))
		return
	}
	if err := h.lifecycle.TransferOwner(c.Request.Context(), cauth.CurrentTenant(c),
		session.UserID, int64(*dto.UserID)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

// LeaveTenant 当前用户主动退出所在空间；退出后强制重新登录。
func (h *Handler) LeaveTenant(c *gin.Context) {
	session := cauth.SessionFrom(c)
	if session == nil {
		api.Fail(c, appErrors.New(appErrors.Unauthorized))
		return
	}
	if err := h.lifecycle.Leave(c.Request.Context(), cauth.CurrentTenant(c), session.UserID); err != nil {
		api.Fail(c, err)
		return
	}
	if h.store != nil {
		_ = h.store.DeleteAllForUser(c.Request.Context(), session.UserID)
	}
	api.OK(c, nil)
}

// UpdateTenantInfo 修改当前空间名称。
func (h *Handler) UpdateTenantInfo(c *gin.Context) {
	var dto TenantInfoUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.TenantName, "空间名称不能为空") },
		func() string { return web.MaxLen(dto.TenantName, 64, "空间名称最多 64 个字符") },
	) {
		return
	}
	if err := h.info.Rename(c.Request.Context(), cauth.CurrentTenant(c), dto.TenantName); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ListMembers(c *gin.Context) {
	vo, err := h.members.List(c.Request.Context(), cauth.CurrentTenant(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) AddMember(c *gin.Context) {
	var dto MemberAddDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Username, "账号不能为空") },
		func() string {
			if len(dto.RoleIDs) == 0 {
				return "至少选择一个角色"
			}
			return ""
		},
	) {
		return
	}
	if err := h.members.Add(c.Request.Context(), cauth.CurrentTenant(c), dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) UpdateMemberRoles(c *gin.Context) {
	userID, ok := web.ParsePathID(c, "userId")
	if !ok {
		return
	}
	var dto MemberRolesDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if len(dto.RoleIDs) == 0 {
		web.FailParam(c, "至少选择一个角色")
		return
	}
	if err := h.members.UpdateRoles(c.Request.Context(), cauth.CurrentTenant(c), userID, toInt64s(dto.RoleIDs)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) RemoveMember(c *gin.Context) {
	userID, ok := web.ParsePathID(c, "userId")
	if !ok {
		return
	}
	session := cauth.SessionFrom(c)
	if err := h.members.Remove(c.Request.Context(), cauth.CurrentTenant(c), userID, session.UserID); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ListRoles(c *gin.Context) {
	vo, err := h.roles.List(c.Request.Context(), cauth.CurrentTenant(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) CreateRole(c *gin.Context) {
	var dto RoleCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.RoleCode, "角色编码不能为空") },
		func() string { return web.RoleCode(strings.TrimSpace(dto.RoleCode)) },
		func() string { return web.Required(dto.RoleName, "角色名称不能为空") },
		func() string {
			if len(dto.PermissionIDs) == 0 {
				return "至少选择一个权限点"
			}
			return ""
		},
	) {
		return
	}
	id, err := h.roles.Create(c.Request.Context(), cauth.CurrentTenant(c), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, api.ID(id))
}

func (h *Handler) UpdateRole(c *gin.Context) {
	roleID, ok := web.ParsePathID(c, "roleId")
	if !ok {
		return
	}
	var dto RoleUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.RoleName, "角色名称不能为空") },
		func() string {
			if len(dto.PermissionIDs) == 0 {
				return "至少选择一个权限点"
			}
			return ""
		},
	) {
		return
	}
	if err := h.roles.Update(c.Request.Context(), cauth.CurrentTenant(c), roleID, dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) DeleteRole(c *gin.Context) {
	roleID, ok := web.ParsePathID(c, "roleId")
	if !ok {
		return
	}
	if err := h.roles.Delete(c.Request.Context(), cauth.CurrentTenant(c), roleID); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ListPermissions(c *gin.Context) {
	vo, err := h.roles.Permissions(c.Request.Context())
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) CreateInvite(c *gin.Context) {
	var dto InviteCreateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if dto.RoleID == nil || *dto.RoleID == 0 {
		web.FailParam(c, "请选择邀请角色")
		return
	}
	if dto.ExpireDays != nil {
		if *dto.ExpireDays < 1 {
			web.FailParam(c, "有效期至少 1 天")
			return
		}
		if *dto.ExpireDays > 30 {
			web.FailParam(c, "有效期最多 30 天")
			return
		}
	}
	if dto.MaxUses != nil {
		if *dto.MaxUses < 1 {
			web.FailParam(c, "使用次数至少 1 次")
			return
		}
		if *dto.MaxUses > 100 {
			web.FailParam(c, "使用次数最多 100 次")
			return
		}
	}
	code, err := h.invites.Create(c.Request.Context(), cauth.CurrentTenant(c), dto)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, code)
}

func (h *Handler) ListInvites(c *gin.Context) {
	vo, err := h.invites.List(c.Request.Context(), cauth.CurrentTenant(c))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) RevokeInvite(c *gin.Context) {
	inviteID, ok := web.ParsePathID(c, "inviteId")
	if !ok {
		return
	}
	if err := h.invites.Revoke(c.Request.Context(), cauth.CurrentTenant(c), inviteID); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func toInt64s(ids []api.ID) []int64 {
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		out = append(out, int64(id))
	}
	return out
}
