//go:build integration

package integration

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fms-go/internal/calendar"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/search"
	"fms-go/internal/common/tenant"
	"fms-go/internal/model"
	"fms-go/internal/relay"
	"fms-go/internal/shopping"
)

// TestSearchProvidersCoverAllModules 校验全局搜索的每个 provider 都能命中并给出正确的跳转地址。
func TestSearchProvidersCoverAllModules(t *testing.T) {
	requireDB(t)

	tenantID := int64(9101)
	owner := int64(1)
	require.NoError(t, testDB.WithContext(context.Background()).Create(&model.SysTenant{
		Base: model.Base{ID: tenantID}, TenantCode: "it-search", TenantName: "IT Search",
		OwnerUserID: &owner, Status: 1,
	}).Error)

	ctx, cancel := context.WithTimeout(tenant.WithTenant(context.Background(), tenantID), 15*time.Second)
	defer cancel()

	const keyword = "ITSearchKey"
	now := time.Now()
	session := &cauth.Session{UserID: owner, TenantID: &tenantID}

	recharge := model.RelayRecharge{
		Platform: keyword, Amount: decimal.NewFromInt(10), PaidTime: now,
		CreditCurrency: "USD", Status: "PAID", SettlementType: "MONTHLY",
	}
	require.NoError(t, testDB.WithContext(ctx).Create(&recharge).Error)

	revenue := model.SiteRevenue{
		SiteName: keyword, Source: "topup", Amount: decimal.NewFromInt(20),
		QuotaCurrency: "USD", ReceivedTime: now, Status: "PAID",
	}
	require.NoError(t, testDB.WithContext(ctx).Create(&revenue).Error)

	checkin := model.SiteCheckinReward{
		SiteName: keyword, CheckinDate: now, CheckinCount: 1,
		QuotaAmount: decimal.NewFromFloat(1.5), QuotaCurrency: "USD",
	}
	require.NoError(t, testDB.WithContext(ctx).Create(&checkin).Error)

	cost := model.SiteOperatingCost{
		Name: keyword, CostType: "server", Amount: decimal.NewFromInt(30),
		CnyAmount: decimal.NewFromInt(30), Currency: "CNY", PaidDate: now, Status: "ACTIVE",
	}
	require.NoError(t, testDB.WithContext(ctx).Create(&cost).Error)

	shoppingItem := model.ShoppingItem{
		Name: keyword, Quantity: decimal.NewFromInt(2), Unit: "个", Status: "TODO", Source: "MANUAL",
	}
	require.NoError(t, testDB.WithContext(ctx).Create(&shoppingItem).Error)

	calendarItem := model.CalendarItem{
		ItemType: "TASK", Title: keyword, StartTime: now, Status: "OPEN", Priority: "NORMAL",
	}
	require.NoError(t, testDB.WithContext(ctx).Create(&calendarItem).Error)

	cases := []struct {
		name   string
		search func() (int, string, string, error)
	}{
		{"relay", func() (int, string, string, error) {
			return firstHit(relay.NewService(testDB).Search(ctx, keyword, 5, session))
		}},
		{"revenue", func() (int, string, string, error) {
			return firstHit(relay.NewRevenueService(testDB).Search(ctx, keyword, 5, session))
		}},
		{"checkin", func() (int, string, string, error) {
			return firstHit(relay.NewCheckinService(testDB).Search(ctx, keyword, 5, session))
		}},
		{"cost", func() (int, string, string, error) {
			return firstHit(relay.NewCostService(testDB).Search(ctx, keyword, 5, session))
		}},
		{"shopping", func() (int, string, string, error) {
			return firstHit(shopping.NewService(testDB, nil).Search(ctx, keyword, 5, session))
		}},
		{"calendar", func() (int, string, string, error) {
			return firstHit(calendar.NewService(testDB).Search(ctx, keyword, 5, session))
		}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			count, title, link, err := tc.search()
			require.NoError(t, err)
			assert.GreaterOrEqual(t, count, 1, "provider %s 应该能搜到刚插入的记录", tc.name)
			assert.NotEmpty(t, title)
			assert.True(t, strings.HasPrefix(link, "/"), "跳转地址应以 / 开头，实际 %q", link)
		})
	}

	// 空关键词不查询
	items, err := relay.NewService(testDB).Search(ctx, "   ", 5, session)
	require.NoError(t, err)
	assert.Empty(t, items)
}

func firstHit(items []search.Item, err error) (int, string, string, error) {
	if err != nil {
		return 0, "", "", err
	}
	if len(items) == 0 {
		return 0, "", "", nil
	}
	return len(items), items[0].Title, items[0].URL, nil
}
