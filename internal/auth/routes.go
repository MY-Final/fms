package auth

import "github.com/gin-gonic/gin"

func (h *Handler) RegisterRoutes(v1 *gin.RouterGroup) {
	group := v1.Group("/auth")
	group.POST("/login", h.Login)
	group.GET("/tenants", h.Tenants)
	group.POST("/tenant/switch", h.SwitchTenant)
	group.GET("/me", h.Me)
	group.PUT("/profile", h.UpdateProfile)
	group.GET("/sessions", h.Sessions)
	group.POST("/sessions/logout-others", h.LogoutOthers)
	group.POST("/logout", h.Logout)
	group.POST("/password/change", h.ChangePassword)
	group.POST("/register/code", h.SendRegisterCode)
	group.POST("/register", h.Register)
	group.POST("/password/code", h.SendResetPasswordCode)
	group.POST("/password/reset", h.ResetPassword)
	group.GET("/invites/:code", h.PreviewInvite)
	group.POST("/invites/:code/accept", h.AcceptInvite)
}
