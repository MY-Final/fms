package auth

import (
	"context"
	"regexp"
	"strings"

	"fms-go/internal/common/actor"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const sessionKey = "fmsSession"
const permKey = "fmsPermissions"

var invitePreview = regexp.MustCompile(`^/api/v1/auth/invites/[^/]+$`)

// Middleware 统一处理登录态、平台超管与租户上下文。
func Middleware(store *Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path
		method := c.Request.Method
		if isPublic(method, path) {
			c.Next()
			return
		}
		token := BearerToken(c.GetHeader("Authorization"))
		if token == "" {
			fail(c, appErrors.Unauthorized)
			return
		}
		session, err := store.Get(c.Request.Context(), token)
		if err != nil {
			fail(c, appErrors.Unauthorized)
			return
		}
		c.Set(sessionKey, session)
		ctx := actor.WithUserID(c.Request.Context(), session.UserID)
		if session.TenantID != nil && *session.TenantID > 0 {
			ctx = tenant.WithTenant(ctx, *session.TenantID)
		}
		c.Request = c.Request.WithContext(ctx)

		if strings.HasPrefix(path, "/api/v1/platform/") && !session.PlatformAdmin {
			fail(c, appErrors.Forbidden)
			return
		}
		if needsTenant(path) && (session.TenantID == nil || *session.TenantID <= 0) {
			failWithMessage(c, appErrors.TenantNotJoined, "请先选择要进入的空间")
			return
		}
		c.Next()
	}
}

func isPublic(method, path string) bool {
	if path == "/api/v1/health" {
		return true
	}
	switch method {
	case "POST":
		switch path {
		case "/api/v1/auth/login",
			"/api/v1/auth/register",
			"/api/v1/auth/register/code",
			"/api/v1/auth/password/code",
			"/api/v1/auth/password/reset":
			return true
		}
	case "GET":
		return invitePreview.MatchString(path)
	}
	return false
}

func needsTenant(path string) bool {
	if !strings.HasPrefix(path, "/api/v1/") {
		return false
	}
	if strings.HasPrefix(path, "/api/v1/auth/") || path == "/api/v1/health" {
		return false
	}
	if strings.HasPrefix(path, "/api/v1/platform/") {
		return false
	}
	return true
}

func fail(c *gin.Context, code appErrors.ErrorCode) {
	c.AbortWithStatusJSON(httpStatus(code), result(c, code.Code, code.Message, nil))
}

func failWithMessage(c *gin.Context, code appErrors.ErrorCode, message string) {
	c.AbortWithStatusJSON(httpStatus(code), result(c, code.Code, message, nil))
}

func result(c *gin.Context, code int, message string, data any) gin.H {
	traceID, _ := c.Get("traceId")
	return gin.H{
		"code":      code,
		"message":   message,
		"data":      data,
		"timestamp": nowMillis(),
		"traceId":   traceID,
	}
}

func httpStatus(code appErrors.ErrorCode) int {
	switch code.Code {
	case appErrors.Unauthorized.Code:
		return 401
	case appErrors.Forbidden.Code:
		return 403
	case appErrors.ResourceNotFound.Code:
		return 404
	}
	return 200
}

func nowMillis() int64 { return timeNow().UnixMilli() }

// SessionFrom 返回当前请求的登录态。
func SessionFrom(c *gin.Context) *Session {
	v, ok := c.Get(sessionKey)
	if !ok {
		return nil
	}
	session, _ := v.(*Session)
	return session
}

// CurrentTenant 返回当前租户 ID（业务接口一定存在）。
func CurrentTenant(c *gin.Context) int64 {
	session := SessionFrom(c)
	if session == nil || session.TenantID == nil {
		return 0
	}
	return *session.TenantID
}

// RequirePermission 按旧 Controller 的 @SaCheckPermission 逐接口校验，权限实时查库。
func RequirePermission(gdb *gorm.DB, codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		session := SessionFrom(c)
		if session == nil {
			fail(c, appErrors.Unauthorized)
			return
		}
		perms, err := permissions(c, gdb, session)
		if err != nil {
			fail(c, appErrors.SystemError)
			return
		}
		for _, code := range codes {
			if !perms[code] {
				fail(c, appErrors.Forbidden)
				return
			}
		}
		c.Next()
	}
}

// HasPermission 供 service 内部做双权限校验（例如购物入库）。
func HasPermission(gdb *gorm.DB, session *Session, code string) bool {
	perms, err := loadPermissions(context.Background(), gdb, session)
	if err != nil {
		return false
	}
	return perms[code]
}

func permissions(c *gin.Context, gdb *gorm.DB, session *Session) (map[string]bool, error) {
	if v, ok := c.Get(permKey); ok {
		if perms, ok := v.(map[string]bool); ok {
			return perms, nil
		}
	}
	perms, err := loadPermissions(c.Request.Context(), gdb, session)
	if err != nil {
		return nil, err
	}
	c.Set(permKey, perms)
	return perms, nil
}

func loadPermissions(ctx context.Context, gdb *gorm.DB, session *Session) (map[string]bool, error) {
	return LoadPermissionSet(ctx, gdb, session)
}

// LoadPermissionSet 实时解析当前用户权限，权限变更后立即生效，不要求重新登录。
func LoadPermissionSet(ctx context.Context, gdb *gorm.DB, session *Session) (map[string]bool, error) {
	out := map[string]bool{}
	if session == nil {
		return out, nil
	}
	var codes []string
	var err error
	if session.PlatformAdmin {
		err = gdb.WithContext(tenant.WithIgnore(ctx)).Raw(
			`SELECT perm_code FROM sys_permission WHERE module = 'platform' AND status = 1 AND deleted = 0`).
			Scan(&codes).Error
	} else {
		if session.TenantID == nil {
			return out, nil
		}
		err = gdb.WithContext(tenant.WithIgnore(ctx)).Raw(`
			SELECT DISTINCT p.perm_code
			FROM sys_user_tenant_role utr
			JOIN sys_role r ON r.id = utr.role_id AND r.status = 1 AND r.deleted = 0
			JOIN sys_role_permission rp ON rp.role_id = utr.role_id AND rp.tenant_id = utr.tenant_id
			JOIN sys_permission p ON p.id = rp.perm_id AND p.status = 1 AND p.deleted = 0
			WHERE utr.user_id = ? AND utr.tenant_id = ?`, session.UserID, *session.TenantID).
			Scan(&codes).Error
	}
	if err != nil {
		return nil, err
	}
	for _, code := range codes {
		out[code] = true
	}
	return out, nil
}

func LoadRoleCodes(ctx context.Context, gdb *gorm.DB, userID, tenantID int64) ([]string, error) {
	var codes []string
	err := gdb.WithContext(tenant.WithIgnore(ctx)).Raw(`
		SELECT DISTINCT r.role_code
		FROM sys_user_tenant_role utr
		JOIN sys_role r ON r.id = utr.role_id AND r.status = 1 AND r.deleted = 0
		WHERE utr.user_id = ? AND utr.tenant_id = ?`, userID, tenantID).Scan(&codes).Error
	if codes == nil {
		codes = []string{}
	}
	return codes, err
}

func LoadTenants(ctx context.Context, gdb *gorm.DB, userID int64) ([]TenantRow, error) {
	var rows []TenantRow
	err := gdb.WithContext(tenant.WithIgnore(ctx)).Raw(`
		SELECT ut.tenant_id AS tenant_id,
		       t.tenant_code AS tenant_code,
		       t.tenant_name AS tenant_name,
		       GROUP_CONCAT(r.role_code ORDER BY r.sort SEPARATOR ',') AS role_codes
		FROM sys_user_tenant ut
		JOIN sys_tenant t ON t.id = ut.tenant_id AND t.deleted = 0
		LEFT JOIN sys_user_tenant_role utr
		       ON utr.tenant_id = ut.tenant_id AND utr.user_id = ut.user_id
		LEFT JOIN sys_role r
		       ON r.id = utr.role_id AND r.status = 1 AND r.deleted = 0
		WHERE ut.user_id = ? AND ut.status = 1
		GROUP BY ut.tenant_id, t.tenant_code, t.tenant_name, t.sort, ut.join_time
		ORDER BY t.sort, ut.join_time`, userID).Scan(&rows).Error
	return rows, err
}

type TenantRow struct {
	TenantID   int64   `gorm:"column:tenant_id"`
	TenantCode string  `gorm:"column:tenant_code"`
	TenantName string  `gorm:"column:tenant_name"`
	RoleCodes  *string `gorm:"column:role_codes"`
}

func RoleList(row TenantRow) []string {
	if row.RoleCodes == nil || strings.TrimSpace(*row.RoleCodes) == "" {
		return []string{}
	}
	parts := strings.Split(*row.RoleCodes, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if v := strings.TrimSpace(part); v != "" {
			out = append(out, v)
		}
	}
	return out
}

var _ = model.SysUser{}
