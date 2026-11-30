package auth

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/notify"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"
	"fms-go/internal/platform/mail"
	tenantSvc "fms-go/internal/tenant"

	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type mailPort interface {
	Snapshot(ctx context.Context) (mail.Config, error)
	SendCode(ctx context.Context, to string, scene mail.Scene, code string) error
}

type Service struct {
	db        *gorm.DB
	rdb       *redis.Client
	store     *cauth.Store
	mail      mailPort
	provision *tenantSvc.ProvisionService
	invites   *tenantSvc.InviteService
	notifier  notify.Notifier
}

func NewService(db *gorm.DB, rdb *redis.Client, store *cauth.Store, mailSvc mailPort,
	provision *tenantSvc.ProvisionService, invites *tenantSvc.InviteService, notifier notify.Notifier) *Service {
	return &Service{db: db, rdb: rdb, store: store, mail: mailSvc, provision: provision,
		invites: invites, notifier: notifier}
}

func (s *Service) Login(ctx context.Context, dto LoginDTO, ip, userAgent string) (LoginVO, error) {
	username := strings.TrimSpace(dto.Username)
	fails, _ := s.failCount(ctx, username)
	if fails >= 5 {
		return LoginVO{}, appErrors.New(appErrors.LoginLocked)
	}
	user := s.findByAccount(ctx, username)
	passwordOK := user != nil && bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(dto.Password)) == nil
	if !passwordOK {
		count, _ := s.increaseFails(ctx, username)
		var userID *int64
		if user != nil {
			userID = &user.ID
		}
		s.writeLoginLog(ctx, username, userID, nil, false, "账号或密码错误", ip, userAgent)
		if count >= 5 {
			return LoginVO{}, appErrors.New(appErrors.LoginLocked)
		}
		return LoginVO{}, appErrors.NewMsg(appErrors.UserPasswordError,
			"账号或密码错误，还可尝试 "+itoa(5-count)+" 次")
	}
	if user.Status != 1 {
		s.writeLoginLog(ctx, username, &user.ID, nil, false, "账号已停用", ip, userAgent)
		return LoginVO{}, appErrors.New(appErrors.UserDisabled)
	}
	s.clearFails(ctx, username)

	tenants, err := cauth.LoadTenants(ctx, s.db, user.ID)
	if err != nil {
		return LoginVO{}, err
	}
	var tenantID *int64
	if len(tenants) == 1 {
		id := tenants[0].TenantID
		tenantID = &id
	}
	session := cauth.Session{
		UserID:           user.ID,
		TenantID:         tenantID,
		PlatformAdmin:    user.IsPlatformAdmin == 1,
		NeedSelectTenant: tenantID == nil,
		IP:               ip,
		UserAgent:        userAgent,
	}
	token, err := s.store.Create(ctx, session)
	if err != nil {
		return LoginVO{}, err
	}
	s.writeLoginLog(ctx, username, &user.ID, tenantID, true, "", ip, userAgent)
	return s.buildLoginVO(ctx, user, token, session, tenants)
}

func (s *Service) MyTenants(ctx context.Context, session *cauth.Session) ([]TenantVO, error) {
	rows, err := cauth.LoadTenants(ctx, s.db, session.UserID)
	if err != nil {
		return nil, err
	}
	out := make([]TenantVO, 0, len(rows))
	for _, row := range rows {
		out = append(out, TenantVO{
			TenantID: apiID(row.TenantID), TenantCode: row.TenantCode,
			TenantName: row.TenantName, Roles: cauth.RoleList(row),
		})
	}
	return out, nil
}

func (s *Service) SwitchTenant(ctx context.Context, session *cauth.Session, oldToken string, dto SwitchTenantDTO,
	ip, userAgent string) (LoginVO, error) {
	if dto.TenantID == nil || *dto.TenantID == 0 {
		return LoginVO{}, appErrors.NewMsg(appErrors.ParamError, "租户ID不能为空")
	}
	tenantID := int64(*dto.TenantID)
	var membership []membershipRow
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Raw(`
		SELECT ut.tenant_id, t.tenant_code, t.tenant_name,
		       ut.status AS member_status, t.status AS tenant_status, t.expire_time
		FROM sys_user_tenant ut
		JOIN sys_tenant t ON t.id = ut.tenant_id AND t.deleted = 0
		WHERE ut.user_id = ? AND ut.tenant_id = ?
		LIMIT 1`, session.UserID, tenantID).Scan(&membership).Error; err != nil {
		return LoginVO{}, err
	}
	if len(membership) == 0 || membership[0].MemberStatus != 1 {
		return LoginVO{}, appErrors.New(appErrors.TenantNotJoined)
	}
	if membership[0].TenantStatus != 1 {
		return LoginVO{}, appErrors.NewMsg(appErrors.TenantNotFound, "该空间已停用")
	}
	if membership[0].ExpireTime != nil && membership[0].ExpireTime.Before(time.Now()) {
		return LoginVO{}, appErrors.NewMsg(appErrors.TenantNotFound, "该空间已到期")
	}
	user := s.findByID(ctx, session.UserID)
	if user == nil || user.Status != 1 {
		return LoginVO{}, appErrors.New(appErrors.UserDisabled)
	}
	_ = s.store.Delete(ctx, oldToken, session)
	newSession := cauth.Session{
		UserID:           user.ID,
		TenantID:         &tenantID,
		PlatformAdmin:    user.IsPlatformAdmin == 1,
		NeedSelectTenant: false,
		IP:               ip,
		UserAgent:        userAgent,
	}
	token, err := s.store.Create(ctx, newSession)
	if err != nil {
		return LoginVO{}, err
	}
	s.writeLoginLog(ctx, user.Username, &user.ID, &tenantID, true, "切换租户", ip, userAgent)
	tenants, err := cauth.LoadTenants(ctx, s.db, user.ID)
	if err != nil {
		return LoginVO{}, err
	}
	return s.buildLoginVO(ctx, user, token, newSession, tenants)
}

// Sessions 列出当前账号的活跃登录会话（不含完整 token）。
func (s *Service) Sessions(ctx context.Context, session *cauth.Session,
	currentToken string) ([]cauth.SessionInfo, error) {
	if session == nil || session.UserID == 0 {
		return nil, appErrors.New(appErrors.Unauthorized)
	}
	return s.store.Sessions(ctx, session.UserID, currentToken)
}

// LogoutOthers 保留当前设备，踢掉该账号的其它会话，返回被踢掉的数量。
func (s *Service) LogoutOthers(ctx context.Context, session *cauth.Session, currentToken string) (int64, error) {
	if session == nil || session.UserID == 0 {
		return 0, appErrors.New(appErrors.Unauthorized)
	}
	return s.store.DeleteOthers(ctx, session.UserID, currentToken)
}

// UpdateProfile 修改当前用户的昵称，并同步更新当前空间内的成员昵称。
func (s *Service) UpdateProfile(ctx context.Context, session *cauth.Session, dto ProfileUpdateDTO) error {
	if session == nil || session.UserID == 0 {
		return appErrors.New(appErrors.Unauthorized)
	}
	nickname := strings.TrimSpace(dto.Nickname)
	user := s.findByID(ctx, session.UserID)
	if user == nil {
		return appErrors.New(appErrors.UserNotFound)
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.SysUser{}).Where("id = ?", user.ID).
			Update("nickname", nickname).Error; err != nil {
			return err
		}
		if session.TenantID == nil {
			return nil
		}
		return tx.WithContext(tenant.WithIgnore(ctx)).
			Model(&model.SysUserTenant{}).
			Where("user_id = ? AND tenant_id = ?", user.ID, *session.TenantID).
			Update("nickname_in_tenant", nickname).Error
	})
}

func (s *Service) CurrentUser(ctx context.Context, session *cauth.Session) (CurrentUserVO, error) {
	user := s.findByID(ctx, session.UserID)
	if user == nil {
		return CurrentUserVO{}, appErrors.New(appErrors.UserNotFound)
	}
	var tenantName *string
	if session.TenantID != nil {
		tenants, err := cauth.LoadTenants(ctx, s.db, user.ID)
		if err != nil {
			return CurrentUserVO{}, err
		}
		for _, row := range tenants {
			if row.TenantID == *session.TenantID {
				name := row.TenantName
				tenantName = &name
				break
			}
		}
	}
	roles := []string{}
	if session.TenantID != nil {
		roles, _ = cauth.LoadRoleCodes(ctx, s.db, user.ID, *session.TenantID)
	}
	perms, err := cauth.LoadPermissionSet(ctx, s.db, session)
	if err != nil {
		return CurrentUserVO{}, err
	}
	return CurrentUserVO{
		UserID:        apiID(user.ID),
		Username:      user.Username,
		Nickname:      user.Nickname,
		PlatformAdmin: user.IsPlatformAdmin == 1,
		TenantID:      apiIDPtr(session.TenantID),
		TenantName:    tenantName,
		Roles:         roles,
		Permissions:   keys(perms),
	}, nil
}

func (s *Service) Logout(ctx context.Context, session *cauth.Session, token string) error {
	return s.store.Delete(ctx, token, session)
}

func (s *Service) ChangePassword(ctx context.Context, session *cauth.Session, oldPassword, newPassword string) error {
	user := s.findByID(ctx, session.UserID)
	if user == nil {
		return appErrors.New(appErrors.UserNotFound)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(oldPassword)) != nil {
		return appErrors.NewMsg(appErrors.UserPasswordError, "当前密码不正确")
	}
	if oldPassword == newPassword {
		return appErrors.NewMsg(appErrors.ParamError, "新密码不能与当前密码相同")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(&model.SysUser{}).Where("id = ?", user.ID).
		Updates(map[string]any{"password": string(hash), "pwd_update_time": now}).Error; err != nil {
		return err
	}
	return s.store.DeleteAllForUser(ctx, user.ID)
}

func (s *Service) SendRegisterCode(ctx context.Context, dto EmailCodeDTO, ip string) error {
	email := normalizeEmail(dto.Email)
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.SysUser{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return appErrors.New(appErrors.EmailExists)
	}
	return s.sendCode(ctx, mail.SceneRegister, email, ip)
}

func (s *Service) SendResetPasswordCode(ctx context.Context, dto EmailCodeDTO, ip string) error {
	email := normalizeEmail(dto.Email)
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.SysUser{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		slog.Info("找回密码：邮箱未注册，静默忽略", "email", email)
		return nil
	}
	return s.sendCode(ctx, mail.SceneResetPassword, email, ip)
}

func (s *Service) Register(ctx context.Context, dto RegisterDTO, ip, userAgent string) (LoginVO, error) {
	email := normalizeEmail(dto.Email)
	username := strings.TrimSpace(dto.Username)
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.SysUser{}).Where("username = ?", username).Count(&count).Error; err != nil {
		return LoginVO{}, err
	}
	if count > 0 {
		return LoginVO{}, appErrors.New(appErrors.UsernameExists)
	}
	count = 0
	if err := s.db.WithContext(ctx).Model(&model.SysUser{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return LoginVO{}, err
	}
	if count > 0 {
		return LoginVO{}, appErrors.New(appErrors.EmailExists)
	}

	var ticket *tenantSvc.InviteTicket
	if dto.InviteCode != nil && strings.TrimSpace(*dto.InviteCode) != "" {
		validated, err := s.invites.ValidateForRegister(ctx, strings.TrimSpace(*dto.InviteCode))
		if err != nil {
			return LoginVO{}, err
		}
		ticket = &validated
	}
	if err := s.verifyCode(ctx, mail.SceneRegister, email, dto.Code); err != nil {
		return LoginVO{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
	if err != nil {
		return LoginVO{}, err
	}
	nickname := username
	if dto.Nickname != nil && strings.TrimSpace(*dto.Nickname) != "" {
		nickname = strings.TrimSpace(*dto.Nickname)
	}
	now := time.Now()
	user := model.SysUser{
		Username:        username,
		Email:           &email,
		EmailVerifiedAt: &now,
		Password:        string(hash),
		Nickname:        nickname,
		Gender:          0,
		Status:          1,
	}
	if err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&user).Error; err != nil {
			if isDuplicate(err) {
				return appErrors.NewMsg(appErrors.EmailExists, "邮箱或用户名已被使用")
			}
			return err
		}
		if ticket != nil {
			if err := s.provision.JoinTenantTx(tx, ticket.TenantID, user.ID, ticket.RoleID); err != nil {
				return err
			}
			return s.invites.ConsumeTx(tx, *ticket)
		}
		_, err := s.provision.CreateDefaultTenantTx(tx, user.ID, nickname)
		return err
	}); err != nil {
		return LoginVO{}, err
	}
	if s.notifier != nil {
		mode := "创建新空间"
		if ticket != nil {
			mode = "接受邀请加入空间"
		}
		s.notifier.NotifyEvent(ctx, notify.EventUserRegistered, "FMS · 新用户注册",
			"用户名："+username+"\n邮箱："+email+"\n方式："+mode)
	}
	return s.Login(ctx, LoginDTO{Username: username, Password: dto.Password}, ip, userAgent)
}

func (s *Service) ResetPassword(ctx context.Context, dto ResetPasswordDTO) error {
	email := normalizeEmail(dto.Email)
	var users []model.SysUser
	if err := s.db.WithContext(ctx).Where("email = ?", email).Limit(1).Find(&users).Error; err != nil {
		return err
	}
	if len(users) == 0 {
		return appErrors.New(appErrors.UserNotFound)
	}
	if err := s.verifyCode(ctx, mail.SceneResetPassword, email, dto.Code); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(dto.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now()
	if err := s.db.WithContext(ctx).Model(&model.SysUser{}).Where("id = ?", users[0].ID).
		Updates(map[string]any{"password": string(hash), "pwd_update_time": now}).Error; err != nil {
		return err
	}
	_ = s.store.DeleteAllForUser(ctx, users[0].ID)
	if s.notifier != nil {
		s.notifier.NotifyEvent(ctx, notify.EventPasswordReset, "FMS · 密码已重置",
			"账号："+users[0].Username+"\n邮箱："+email+"\n该账号的全部会话已下线。")
	}
	return nil
}

func (s *Service) buildLoginVO(ctx context.Context, user *userAuthRow, token string,
	session cauth.Session, tenants []cauth.TenantRow) (LoginVO, error) {
	tenantVOs := make([]TenantVO, 0, len(tenants))
	var tenantName *string
	for _, row := range tenants {
		vo := TenantVO{TenantID: apiID(row.TenantID), TenantCode: row.TenantCode,
			TenantName: row.TenantName, Roles: cauth.RoleList(row)}
		tenantVOs = append(tenantVOs, vo)
		if session.TenantID != nil && row.TenantID == *session.TenantID {
			name := row.TenantName
			tenantName = &name
		}
	}
	roles := []string{}
	if session.TenantID != nil {
		roles, _ = cauth.LoadRoleCodes(ctx, s.db, user.ID, *session.TenantID)
	}
	perms, err := cauth.LoadPermissionSet(ctx, s.db, &session)
	if err != nil {
		return LoginVO{}, err
	}
	return LoginVO{
		Token:            token,
		UserID:           apiID(user.ID),
		Nickname:         user.Nickname,
		TenantID:         apiIDPtr(session.TenantID),
		TenantName:       tenantName,
		Roles:            roles,
		Permissions:      keys(perms),
		NeedSelectTenant: session.TenantID == nil,
		Tenants:          tenantVOs,
	}, nil
}

func (s *Service) findByAccount(ctx context.Context, account string) *userAuthRow {
	var rows []userAuthRow
	err := s.db.WithContext(tenant.WithIgnore(ctx)).Raw(`
		SELECT id, username, password, nickname, status, is_platform_admin
		FROM sys_user
		WHERE (username = ? OR (email = ? AND email_verified_at IS NOT NULL))
		  AND deleted = 0
		LIMIT 1`, account, account).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil
	}
	return &rows[0]
}

func (s *Service) findByID(ctx context.Context, id int64) *userAuthRow {
	var rows []userAuthRow
	err := s.db.WithContext(tenant.WithIgnore(ctx)).Raw(`
		SELECT id, username, password, nickname, status, is_platform_admin
		FROM sys_user WHERE id = ? AND deleted = 0 LIMIT 1`, id).Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return nil
	}
	return &rows[0]
}

func (s *Service) isPlatformAdmin(ctx context.Context, userID int64) bool {
	user := s.findByID(ctx, userID)
	return user != nil && user.IsPlatformAdmin == 1
}

func (s *Service) writeLoginLog(ctx context.Context, username string, userID, tenantID *int64,
	success bool, message, ip, userAgent string) {
	row := model.SysLoginLog{
		TenantID:  tenantID,
		UserID:    userID,
		Username:  truncate(username, 32),
		LoginType: "PASSWORD",
		Success:   boolInt(success),
		Message:   nilIfBlank(message, 200),
		IP:        nilIfBlank(ip, 45),
		UserAgent: nilIfBlank(userAgent, 500),
		LoginTime: time.Now(),
	}
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).Create(&row).Error; err != nil {
		slog.Warn("写入登录日志失败", "error", err.Error())
	}
}

func (s *Service) failKey(username string) string { return "fms:login:fail:" + username }

func (s *Service) failCount(ctx context.Context, username string) (int, error) {
	value, err := s.rdb.Get(ctx, s.failKey(username)).Int()
	if errors.Is(err, redis.Nil) {
		return 0, nil
	}
	return value, err
}

func (s *Service) increaseFails(ctx context.Context, username string) (int, error) {
	key := s.failKey(username)
	count, err := s.rdb.Incr(ctx, key).Result()
	if err != nil {
		return 1, err
	}
	if count == 1 {
		s.rdb.Expire(ctx, key, 15*time.Minute)
	}
	return int(count), nil
}

func (s *Service) clearFails(ctx context.Context, username string) {
	s.rdb.Del(ctx, s.failKey(username))
}

func keys(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for key := range set {
		out = append(out, key)
	}
	return out
}

func apiID(v int64) api.ID { return api.ID(v) }
func apiIDPtr(v *int64) *api.ID {
	if v == nil {
		return nil
	}
	id := api.ID(*v)
	return &id
}
func strPtr(v string) *string { return &v }

func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

func truncate(text string, max int) string {
	if len(text) <= max {
		return text
	}
	return text[:max]
}

func nilIfBlank(text string, max int) *string {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	v := truncate(text, max)
	return &v
}

func boolInt(v bool) int8 {
	if v {
		return 1
	}
	return 0
}

func itoa(v int) string { return intString(v) }

func intString(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func isDuplicate(err error) bool {
	if err == nil {
		return false
	}
	text := strings.ToLower(err.Error())
	return strings.Contains(text, "duplicate") || strings.Contains(text, "1062")
}
