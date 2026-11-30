package auth

import (
	"net"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/web"
	tenantSvc "fms-go/internal/tenant"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc     *Service
	invites *tenantSvc.InviteService
}

func NewHandler(svc *Service, invites *tenantSvc.InviteService) *Handler {
	return &Handler{svc: svc, invites: invites}
}

func (h *Handler) Login(c *gin.Context) {
	var dto LoginDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Username, "账号不能为空") },
		func() string { return web.Required(dto.Password, "密码不能为空") },
	) {
		return
	}
	vo, err := h.svc.Login(c.Request.Context(), dto, clientIP(c), c.GetHeader("User-Agent"))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) Tenants(c *gin.Context) {
	session := cauth.SessionFrom(c)
	vo, err := h.svc.MyTenants(c.Request.Context(), session)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) SwitchTenant(c *gin.Context) {
	session := cauth.SessionFrom(c)
	var dto SwitchTenantDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if dto.TenantID == nil || *dto.TenantID == 0 {
		web.FailParam(c, "租户ID不能为空")
		return
	}
	token := cauth.BearerToken(c.GetHeader("Authorization"))
	vo, err := h.svc.SwitchTenant(c.Request.Context(), session, token, dto, clientIP(c), c.GetHeader("User-Agent"))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) Me(c *gin.Context) {
	session := cauth.SessionFrom(c)
	vo, err := h.svc.CurrentUser(c.Request.Context(), session)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	var dto ProfileUpdateDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Nickname, "昵称不能为空") },
		func() string { return web.MaxLen(dto.Nickname, 32, "昵称最多 32 个字符") },
	) {
		return
	}
	if err := h.svc.UpdateProfile(c.Request.Context(), cauth.SessionFrom(c), dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

// Sessions 列出当前账号的登录设备。
func (h *Handler) Sessions(c *gin.Context) {
	token := cauth.BearerToken(c.GetHeader("Authorization"))
	rows, err := h.svc.Sessions(c.Request.Context(), cauth.SessionFrom(c), token)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, rows)
}

// LogoutOthers 退出除当前设备外的其它登录设备。
func (h *Handler) LogoutOthers(c *gin.Context) {
	token := cauth.BearerToken(c.GetHeader("Authorization"))
	count, err := h.svc.LogoutOthers(c.Request.Context(), cauth.SessionFrom(c), token)
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, count)
}

func (h *Handler) Logout(c *gin.Context) {
	session := cauth.SessionFrom(c)
	token := cauth.BearerToken(c.GetHeader("Authorization"))
	if err := h.svc.Logout(c.Request.Context(), session, token); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ChangePassword(c *gin.Context) {
	session := cauth.SessionFrom(c)
	var dto PasswordChangeDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.OldPassword, "请输入当前密码") },
		func() string { return web.Required(dto.NewPassword, "请输入新密码") },
		func() string {
			if n := len([]rune(dto.NewPassword)); n < 8 || n > 64 {
				return "新密码长度需为 8-64 位"
			}
			return ""
		},
	) {
		return
	}
	if err := h.svc.ChangePassword(c.Request.Context(), session, dto.OldPassword, dto.NewPassword); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) SendRegisterCode(c *gin.Context) {
	var dto EmailCodeDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateEmail(c, dto.Email) {
		return
	}
	if err := h.svc.SendRegisterCode(c.Request.Context(), dto, clientIP(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) Register(c *gin.Context) {
	var dto RegisterDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Email, "邮箱不能为空") },
		func() string { return web.Email(dto.Email) },
		func() string { return web.MaxLen(dto.Email, 64, "邮箱过长") },
		func() string { return web.Required(dto.Code, "验证码不能为空") },
		func() string { return web.Code(dto.Code) },
		func() string { return web.Required(dto.Username, "用户名不能为空") },
		func() string { return web.Username(dto.Username) },
		func() string { return web.Required(dto.Password, "密码不能为空") },
		func() string { return web.Password(dto.Password) },
		func() string {
			if dto.Nickname != nil {
				return web.MaxLen(*dto.Nickname, 32, "昵称最多 32 个字符")
			}
			return ""
		},
	) {
		return
	}
	vo, err := h.svc.Register(c.Request.Context(), dto, clientIP(c), c.GetHeader("User-Agent"))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) SendResetPasswordCode(c *gin.Context) {
	var dto EmailCodeDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !validateEmail(c, dto.Email) {
		return
	}
	if err := h.svc.SendResetPasswordCode(c.Request.Context(), dto, clientIP(c)); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) ResetPassword(c *gin.Context) {
	var dto ResetPasswordDTO
	if !api.BindJSON(c, &dto) {
		return
	}
	if !web.Validate(web.Failer(c),
		func() string { return web.Required(dto.Email, "邮箱不能为空") },
		func() string { return web.Email(dto.Email) },
		func() string { return web.MaxLen(dto.Email, 64, "邮箱过长") },
		func() string { return web.Required(dto.Code, "验证码不能为空") },
		func() string { return web.Code(dto.Code) },
		func() string { return web.Required(dto.NewPassword, "新密码不能为空") },
		func() string { return web.Password(dto.NewPassword) },
	) {
		return
	}
	if err := h.svc.ResetPassword(c.Request.Context(), dto); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func (h *Handler) PreviewInvite(c *gin.Context) {
	vo, err := h.invites.Preview(c.Request.Context(), c.Param("code"))
	if err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, vo)
}

func (h *Handler) AcceptInvite(c *gin.Context) {
	session := cauth.SessionFrom(c)
	if err := h.invites.Accept(c.Request.Context(), session.UserID, c.Param("code")); err != nil {
		api.Fail(c, err)
		return
	}
	api.OK(c, nil)
}

func validateEmail(c *gin.Context, email string) bool {
	return web.Validate(web.Failer(c),
		func() string { return web.Required(email, "邮箱不能为空") },
		func() string { return web.Email(email) },
		func() string { return web.MaxLen(email, 64, "邮箱过长") },
	)
}

func clientIP(c *gin.Context) string {
	if forwarded := c.GetHeader("X-Forwarded-For"); strings.TrimSpace(forwarded) != "" {
		if comma := strings.Index(forwarded, ","); comma > 0 {
			return strings.TrimSpace(forwarded[:comma])
		}
		return strings.TrimSpace(forwarded)
	}
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err == nil {
		return host
	}
	return c.Request.RemoteAddr
}

var _ = time.Now
