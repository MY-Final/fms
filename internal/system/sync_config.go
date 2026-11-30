package system

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"fms-go/internal/common/api"
	"fms-go/internal/common/crypto"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/id"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

type SyncConfigUpdateDTO struct {
	SiteName        string `json:"siteName"`
	BaseURL         string `json:"baseUrl"`
	AccessToken     string `json:"accessToken"`
	ClearToken      bool   `json:"clearToken"`
	APIUserID       string `json:"apiUserId"`
	ExcludedUsers   string `json:"excludedUsers"`
	AutoSyncEnabled *bool  `json:"autoSyncEnabled"`
}

type SyncTestDTO struct {
	BaseURL     string `json:"baseUrl"`
	AccessToken string `json:"accessToken"`
	APIUserID   string `json:"apiUserId"`
}

type SyncConfigVO struct {
	SiteName        string    `json:"siteName"`
	Provider        string    `json:"provider"`
	BaseURL         string    `json:"baseUrl"`
	TokenMasked     string    `json:"tokenMasked"`
	TokenConfigured bool      `json:"tokenConfigured"`
	APIUserID       string    `json:"apiUserId"`
	ExcludedUsers   string    `json:"excludedUsers"`
	AutoSyncEnabled bool      `json:"autoSyncEnabled"`
	LastSyncAt      *api.Time `json:"lastSyncAt"`
	LastSyncStatus  *string   `json:"lastSyncStatus"`
	LastSyncMessage *string   `json:"lastSyncMessage"`
	UpdateTime      api.Time  `json:"updateTime"`
}

type SyncTestVO struct {
	Connected bool   `json:"connected"`
	UserID    int    `json:"userId"`
	Username  string `json:"username"`
	Message   string `json:"message"`
}

type SyncCredentials struct {
	SiteName       string
	BaseURL        string
	AccessToken    string
	APIUserID      string
	ExcludedUsers  string
	LastSyncStatus string
}

type SyncConfigService struct {
	db     *gorm.DB
	encKey string
	client *http.Client
}

func NewSyncConfigService(db *gorm.DB, encKey string) *SyncConfigService {
	return &SyncConfigService{
		db:     db,
		encKey: encKey,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

func (s *SyncConfigService) Get(ctx context.Context) (SyncConfigVO, error) {
	cfg, err := s.requireConfig(ctx)
	if err != nil {
		return SyncConfigVO{}, err
	}
	return s.toVO(cfg), nil
}

func (s *SyncConfigService) Update(ctx context.Context, dto SyncConfigUpdateDTO) error {
	cfg, err := s.requireConfig(ctx)
	if err != nil {
		return err
	}
	if site := strings.TrimSpace(dto.SiteName); site != "" {
		cfg.SiteName = site
	}
	cfg.BaseURL = strings.TrimRight(strings.TrimSpace(dto.BaseURL), "/")
	if cfg.BaseURL != "" && !strings.HasPrefix(cfg.BaseURL, "http://") && !strings.HasPrefix(cfg.BaseURL, "https://") {
		return appErrors.New(appErrors.RelaySyncURLInvalid)
	}
	if apiUser := strings.TrimSpace(dto.APIUserID); apiUser != "" {
		cfg.APIUserID = apiUser
	} else {
		cfg.APIUserID = "1"
	}
	cfg.ExcludedUsers = strings.TrimSpace(dto.ExcludedUsers)
	if dto.AutoSyncEnabled != nil {
		if *dto.AutoSyncEnabled {
			cfg.AutoSyncEnabled = 1
		} else {
			cfg.AutoSyncEnabled = 0
		}
	}

	if dto.ClearToken {
		cfg.AccessToken = nil
	} else if rawToken := strings.TrimSpace(dto.AccessToken); rawToken != "" {
		encrypted, err := crypto.EncryptString(s.encKey, rawToken)
		if err != nil {
			return err
		}
		cfg.AccessToken = &encrypted
	}

	return s.db.WithContext(ctx).Model(&model.RelaySyncConfig{}).
		Where("id = ?", cfg.ID).
		Updates(map[string]any{
			"site_name":         cfg.SiteName,
			"base_url":          cfg.BaseURL,
			"access_token":      cfg.AccessToken,
			"api_user_id":       cfg.APIUserID,
			"excluded_users":    cfg.ExcludedUsers,
			"auto_sync_enabled": cfg.AutoSyncEnabled,
		}).Error
}

func (s *SyncConfigService) DecryptedConfig(ctx context.Context) (SyncCredentials, error) {
	cfg, err := s.requireConfig(ctx)
	if err != nil {
		return SyncCredentials{}, err
	}
	if strings.TrimSpace(cfg.BaseURL) == "" || cfg.AccessToken == nil || strings.TrimSpace(*cfg.AccessToken) == "" {
		return SyncCredentials{}, appErrors.New(appErrors.RelaySyncNotConfigured)
	}
	plainToken, err := crypto.DecryptString(s.encKey, *cfg.AccessToken)
	if err != nil {
		return SyncCredentials{}, appErrors.NewMsg(appErrors.SystemError, "同步 Token 解密失败，请重新配置")
	}
	lastStatus := ""
	if cfg.LastSyncStatus != nil {
		lastStatus = strings.ToUpper(strings.TrimSpace(*cfg.LastSyncStatus))
	}
	return SyncCredentials{
		LastSyncStatus: lastStatus,
		SiteName:      cfg.SiteName,
		BaseURL:       strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/"),
		AccessToken:   strings.TrimSpace(plainToken),
		APIUserID:     valueOrDefaultStr(cfg.APIUserID, "1"),
		ExcludedUsers: cfg.ExcludedUsers,
	}, nil
}

func (s *SyncConfigService) RecordSyncResult(ctx context.Context, status, message string) {
	cfg, err := s.requireConfig(ctx)
	if err != nil {
		return
	}
	now := time.Now()
	if len([]rune(message)) > 480 {
		message = string([]rune(message)[:480])
	}
	_ = s.db.WithContext(ctx).Model(&model.RelaySyncConfig{}).
		Where("id = ?", cfg.ID).
		Updates(map[string]any{
			"last_sync_at":      now,
			"last_sync_status":  status,
			"last_sync_message": message,
		}).Error
}

func (s *SyncConfigService) TestConnection(ctx context.Context, dto SyncTestDTO) (SyncTestVO, error) {
	baseURL := strings.TrimRight(strings.TrimSpace(dto.BaseURL), "/")
	token := strings.TrimSpace(dto.AccessToken)
	apiUserID := strings.TrimSpace(dto.APIUserID)

	if baseURL == "" || token == "" {
		saved, err := s.DecryptedConfig(ctx)
		if err != nil {
			if baseURL == "" && token == "" {
				return SyncTestVO{}, err
			}
		} else {
			if baseURL == "" {
				baseURL = saved.BaseURL
			}
			if token == "" {
				token = saved.AccessToken
			}
			if apiUserID == "" {
				apiUserID = saved.APIUserID
			}
		}
	}
	if baseURL == "" || token == "" {
		return SyncTestVO{}, appErrors.New(appErrors.RelaySyncNotConfigured)
	}
	if !strings.HasPrefix(baseURL, "http://") && !strings.HasPrefix(baseURL, "https://") {
		return SyncTestVO{}, appErrors.New(appErrors.RelaySyncURLInvalid)
	}
	if apiUserID == "" {
		apiUserID = "1"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/user/self", nil)
	if err != nil {
		return SyncTestVO{}, appErrors.NewMsg(appErrors.RelaySyncFailed, err.Error())
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("New-Api-User", apiUserID)

	resp, err := s.client.Do(req)
	if err != nil {
		return SyncTestVO{}, appErrors.NewMsg(appErrors.RelaySyncFailed, "请求站点失败: "+err.Error())
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))

	var parsed struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
		Data    struct {
			ID       int    `json:"id"`
			Username string `json:"username"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return SyncTestVO{}, appErrors.NewMsg(appErrors.RelaySyncFailed, fmt.Sprintf("响应解析失败 (HTTP %d)", resp.StatusCode))
	}
	if resp.StatusCode >= 400 || !parsed.Success {
		msg := parsed.Message
		if msg == "" {
			msg = fmt.Sprintf("HTTP %d", resp.StatusCode)
		}
		return SyncTestVO{}, appErrors.NewMsg(appErrors.RelaySyncFailed, "站点认证失败: "+msg)
	}

	return SyncTestVO{
		Connected: true,
		UserID:    parsed.Data.ID,
		Username:  parsed.Data.Username,
		Message:   fmt.Sprintf("连接成功（用户 #%d %s）", parsed.Data.ID, parsed.Data.Username),
	}, nil
}

func (s *SyncConfigService) requireConfig(ctx context.Context) (model.RelaySyncConfig, error) {
	var cfg model.RelaySyncConfig
	if err := s.db.WithContext(ctx).Where("provider = ?", "newapi").Limit(1).Find(&cfg).Error; err != nil {
		return cfg, err
	}
	if cfg.ID != 0 {
		return cfg, nil
	}
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return cfg, appErrors.NewMsg(appErrors.Unauthorized, "请先选择空间")
	}
	cfg = model.RelaySyncConfig{
		Base:            model.Base{ID: id.Next()},
		TenantID:        tenantID,
		SiteName:        "kunrouter",
		Provider:        "newapi",
		BaseURL:         "",
		APIUserID:       "1",
		ExcludedUsers:   "final,final_test,bot",
		AutoSyncEnabled: 1,
	}
	if err := s.db.WithContext(ctx).Create(&cfg).Error; err != nil {
		return cfg, err
	}
	return cfg, nil
}

func (s *SyncConfigService) toVO(cfg model.RelaySyncConfig) SyncConfigVO {
	plain := ""
	configured := false
	if cfg.AccessToken != nil && strings.TrimSpace(*cfg.AccessToken) != "" {
		configured = true
		if decrypted, err := crypto.DecryptString(s.encKey, *cfg.AccessToken); err == nil {
			plain = decrypted
		}
	}
	var lastAt *api.Time
	if cfg.LastSyncAt != nil {
		t := api.Time{Time: *cfg.LastSyncAt}
		lastAt = &t
	}
	return SyncConfigVO{
		SiteName:        cfg.SiteName,
		Provider:        cfg.Provider,
		BaseURL:         cfg.BaseURL,
		TokenMasked:     maskSecret(plain),
		TokenConfigured: configured,
		APIUserID:       valueOrDefaultStr(cfg.APIUserID, "1"),
		ExcludedUsers:   cfg.ExcludedUsers,
		AutoSyncEnabled: cfg.AutoSyncEnabled == 1,
		LastSyncAt:      lastAt,
		LastSyncStatus:  cfg.LastSyncStatus,
		LastSyncMessage: cfg.LastSyncMessage,
		UpdateTime:      api.Time{Time: cfg.UpdateTime},
	}
}

func valueOrDefaultStr(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return strings.TrimSpace(v)
}

// AutoSyncTenantIDs 返回所有已开启自动同步且凭证齐全的活跃租户 ID。
func (s *SyncConfigService) AutoSyncTenantIDs(ctx context.Context) ([]int64, error) {
	var tenantIDs []int64
	err := s.db.WithContext(tenant.WithIgnore(ctx)).
		Table("relay_sync_config c").
		Joins("JOIN sys_tenant t ON t.id = c.tenant_id AND t.status = 1 AND t.deleted = 0").
		Where("c.deleted = 0 AND c.auto_sync_enabled = 1 AND c.base_url <> '' AND c.access_token IS NOT NULL AND c.access_token <> ''").
		Distinct("c.tenant_id").
		Pluck("c.tenant_id", &tenantIDs).Error
	return tenantIDs, err
}
