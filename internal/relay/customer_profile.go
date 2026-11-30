package relay

import (
	"context"
	"strings"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"

	"gorm.io/gorm"
)

// CustomerProfileDTO 客户档案编辑入参。
type CustomerProfileDTO struct {
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
	Tags    []string `json:"tags"`
	Remark  string   `json:"remark"`
}

// CustomerProfileVO 客户档案。
type CustomerProfileVO struct {
	ID      api.ID   `json:"id"`
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
	Tags    []string `json:"tags"`
	Remark  *string  `json:"remark"`
	Status  int8     `json:"status"`
}

type customerProfile struct {
	ID      int64
	Name    string
	Aliases []string
	Tags    []string
	Remark  *string
	Status  int8
}

// Profiles 列出当前空间的客户档案，供台账归并与收入录入联想使用。
func (s *RevenueService) Profiles(ctx context.Context, session *cauth.Session) ([]CustomerProfileVO, error) {
	if session == nil || session.TenantID == nil {
		return nil, appErrors.New(appErrors.Unauthorized)
	}
	profiles, err := s.listProfiles(ctx, *session.TenantID)
	if err != nil {
		return nil, err
	}
	out := make([]CustomerProfileVO, 0, len(profiles))
	for _, profile := range profiles {
		out = append(out, CustomerProfileVO{
			ID: api.ID(profile.ID), Name: profile.Name, Aliases: profile.Aliases,
			Tags: profile.Tags, Remark: profile.Remark, Status: profile.Status,
		})
	}
	return out, nil
}

// SaveProfile 新建或更新客户档案；id 为 0 时新建。
func (s *RevenueService) SaveProfile(ctx context.Context, id int64, dto CustomerProfileDTO,
	session *cauth.Session) (int64, error) {
	if session == nil || session.TenantID == nil {
		return 0, appErrors.New(appErrors.Unauthorized)
	}
	name, aliases, tags, err := normalizeProfile(dto)
	if err != nil {
		return 0, err
	}
	tenantID := *session.TenantID
	db := s.db.WithContext(tenant.WithIgnore(ctx))

	var conflict int64
	if err := db.Model(&model.RelayCustomer{}).
		Where("tenant_id = ? AND name = ? AND id <> ?", tenantID, name, id).
		Count(&conflict).Error; err != nil {
		return 0, err
	}
	if conflict > 0 {
		return 0, appErrors.NewMsg(appErrors.ParamError, "已存在同名客户档案："+name)
	}

	aliasText := strings.Join(aliases, ",")
	tagText := strings.Join(tags, ",")
	if id <= 0 {
		row := model.RelayCustomer{
			TenantID: tenantID, Name: name, Aliases: nullable(aliasText),
			Tags: nullable(tagText), Remark: nullable(dto.Remark), Status: 1,
		}
		if err := s.db.WithContext(ctx).Create(&row).Error; err != nil {
			return 0, err
		}
		return row.ID, nil
	}

	result := db.Model(&model.RelayCustomer{}).
		Where("id = ? AND tenant_id = ?", id, tenantID).
		Updates(map[string]any{
			"name": name, "aliases": nullable(aliasText), "tags": nullable(tagText),
			"remark": nullable(dto.Remark),
		})
	if result.Error != nil {
		return 0, result.Error
	}
	if result.RowsAffected == 0 {
		return 0, appErrors.NewMsg(appErrors.ParamError, "客户档案不存在")
	}
	return id, nil
}

// DeleteProfile 删除客户档案；收入流水里的原始客户名保持不变。
func (s *RevenueService) DeleteProfile(ctx context.Context, id int64, session *cauth.Session) error {
	if session == nil || session.TenantID == nil {
		return appErrors.New(appErrors.Unauthorized)
	}
	result := s.db.WithContext(tenant.WithIgnore(ctx)).Model(&model.RelayCustomer{}).
		Where("id = ? AND tenant_id = ?", id, *session.TenantID).
		Update("deleted", 1)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return appErrors.NewMsg(appErrors.ParamError, "客户档案不存在")
	}
	return nil
}

func (s *RevenueService) listProfiles(ctx context.Context, tenantID int64) ([]customerProfile, error) {
	var rows []model.RelayCustomer
	if err := s.db.WithContext(tenant.WithIgnore(ctx)).
		Where("tenant_id = ? AND status = 1", tenantID).
		Order("name ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]customerProfile, 0, len(rows))
	for _, row := range rows {
		out = append(out, customerProfile{
			ID: row.ID, Name: row.Name,
			Aliases: splitList(row.Aliases), Tags: splitList(row.Tags),
			Remark: row.Remark, Status: row.Status,
		})
	}
	return out, nil
}

func normalizeProfile(dto CustomerProfileDTO) (string, []string, []string, error) {
	name := strings.TrimSpace(dto.Name)
	if name == "" {
		return "", nil, nil, appErrors.NewMsg(appErrors.ParamError, "客户名不能为空")
	}
	if len([]rune(name)) > 100 {
		return "", nil, nil, appErrors.NewMsg(appErrors.ParamError, "客户名最多 100 个字符")
	}
	if strings.Contains(name, ",") {
		return "", nil, nil, appErrors.NewMsg(appErrors.ParamError, "客户名不能包含英文逗号")
	}
	aliases, err := normalizeList(dto.Aliases, 60, 100, "别名")
	if err != nil {
		return "", nil, nil, err
	}
	for _, alias := range aliases {
		if alias == name {
			return "", nil, nil, appErrors.NewMsg(appErrors.ParamError, "别名不能与主名相同")
		}
	}
	tags, err := normalizeList(dto.Tags, 10, 20, "标签")
	if err != nil {
		return "", nil, nil, err
	}
	if len([]rune(dto.Remark)) > 500 {
		return "", nil, nil, appErrors.NewMsg(appErrors.ParamError, "备注最多 500 个字符")
	}
	return name, aliases, tags, nil
}

func normalizeList(values []string, maxItems, maxLen int, label string) ([]string, error) {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, raw := range values {
		value := strings.TrimSpace(raw)
		if value == "" {
			continue
		}
		if strings.Contains(value, ",") {
			return nil, appErrors.NewMsg(appErrors.ParamError, label+"不能包含英文逗号")
		}
		if len([]rune(value)) > maxLen {
			return nil, appErrors.NewMsg(appErrors.ParamError,
				label+"「"+value+"」超过 "+itoa(maxLen)+" 个字符")
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	if len(out) > maxItems {
		return nil, appErrors.NewMsg(appErrors.ParamError, label+"最多 "+itoa(maxItems)+" 个")
	}
	return out, nil
}

func splitList(value *string) []string {
	out := []string{}
	if value == nil || strings.TrimSpace(*value) == "" {
		return out
	}
	for _, item := range strings.Split(*value, ",") {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func nullable(value string) *string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	negative := value < 0
	if negative {
		value = -value
	}
	var buf [20]byte
	i := len(buf)
	for value > 0 {
		i--
		buf[i] = byte('0' + value%10)
		value /= 10
	}
	if negative {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

var _ = gorm.ErrRecordNotFound
