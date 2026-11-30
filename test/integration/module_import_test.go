//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fms-go/internal/bill"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/tenant"
	"fms-go/internal/medical"
	"fms-go/internal/model"
	"fms-go/internal/shopping"
	"fms-go/internal/subscription"
)

// TestModuleImports 覆盖订阅/账单/购物/就诊四个模块的 CSV 批量导入。
func TestModuleImports(t *testing.T) {
	requireDB(t)

	tenantID := int64(9106)
	owner := int64(1)
	require.NoError(t, testDB.WithContext(context.Background()).Create(&model.SysTenant{
		Base: model.Base{ID: tenantID}, TenantCode: "it-import", TenantName: "IT Import",
		OwnerUserID: &owner, Status: 1,
	}).Error)

	ctx, cancel := context.WithTimeout(tenant.WithTenant(context.Background(), tenantID), 20*time.Second)
	defer cancel()
	session := &cauth.Session{UserID: owner, TenantID: &tenantID}
	neg := decimal.Zero
	_ = neg

	// 订阅
	subCSV := []byte("名称,账单周期,价格,币种,开始日期,自动续费,状态\n" +
		"导入会员A,年度,99,CNY,2026-01-01,是,在用\n" +
		",,,,,,\n")
	subRes, err := subscription.NewItemService(testDB).Import(ctx, subCSV, "sub.csv", "skip", session)
	require.NoError(t, err)
	assert.Equal(t, 1, subRes.Success)
	assert.Equal(t, 1, subRes.Skipped, "空行应被跳过")

	var subs []model.SubscriptionItem
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).
		Where("tenant_id = ? AND name LIKE ?", tenantID, "导入会员%").Find(&subs).Error)
	require.Len(t, subs, 1)
	var yearly *model.SubscriptionItem
	for i := range subs {
		if subs[i].Name == "导入会员A" {
			yearly = &subs[i]
		}
	}
	require.NotNil(t, yearly)
	assert.Equal(t, "YEARLY", yearly.BillingCycle)
	assert.True(t, yearly.Price.Equal(decimal.NewFromInt(99)))
	assert.NotNil(t, yearly.EndDate, "年度订阅应自动算出结束日期")

	// 账单
	billCSV := []byte("名称,金额,周期,下次到期,自动缴费,状态\n" +
		"导入账单A,120.5,月度,2026-12-01,否,启用\n" +
		"导入账单B,10,月度,,否,启用\n")
	billRes, err := bill.NewService(testDB).Import(ctx, billCSV, "bill.csv", "skip", session)
	require.NoError(t, err)
	assert.Equal(t, 1, billRes.Success)
	assert.Equal(t, 1, billRes.Failed, "缺少下次到期的行应失败")

	var bills []model.BillItem
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).
		Where("tenant_id = ? AND name = ?", tenantID, "导入账单A").Find(&bills).Error)
	require.Len(t, bills, 1)
	assert.Equal(t, "MONTHLY", bills[0].Cycle)
	assert.True(t, bills[0].Amount.Decimal.Equal(decimal.RequireFromString("120.5")))

	// 购物清单
	shoppingCSV := []byte("名称,数量,单位,状态\n导入物品A,3,包,待买\n")
	shopRes, err := shopping.NewService(testDB, nil).Import(ctx, shoppingCSV, "shop.csv", "skip", session)
	require.NoError(t, err)
	assert.Equal(t, 1, shopRes.Success)
	var shops []model.ShoppingItem
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).
		Where("tenant_id = ? AND name = ?", tenantID, "导入物品A").Find(&shops).Error)
	require.Len(t, shops, 1)
	assert.Equal(t, "TODO", shops[0].Status)
	assert.True(t, shops[0].Quantity.Equal(decimal.NewFromInt(3)))

	// 就诊记录：需要先有健康档案成员
	member := model.MedicalMember{TenantID: tenantID, Name: "导入测试成员", Relation: "SELF"}
	require.NoError(t, testDB.WithContext(ctx).Create(&member).Error)
	visitCSV := []byte("就诊人,就诊类型,就诊日期,医院,总费用,报销状态,可见性\n" +
		"导入测试成员,门诊,2026-11-01,市一医院,100.5,无需报销,空间成员可见\n" +
		"不存在的成员,门诊,2026-11-01,市一医院,10,,空间成员可见\n")
	visitRes, err := medical.NewVisitService(testDB).ImportVisits(ctx, visitCSV, "visit.csv", "skip", session)
	require.NoError(t, err)
	assert.Equal(t, 1, visitRes.Success)
	assert.Equal(t, 1, visitRes.Failed, "成员不存在应失败")

	var visits []model.MedicalVisit

	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).
		Where("tenant_id = ? AND hospital = ?", tenantID, "市一医院").Find(&visits).Error)
	require.Len(t, visits, 1)
	assert.Equal(t, member.ID, visits[0].MemberID)
	assert.Equal(t, "OUTPATIENT", visits[0].VisitType)
	assert.True(t, visits[0].TotalAmount.Equal(decimal.RequireFromString("100.5")))

	// 严格模式：有错误时不写入任何行
	strictCSV := []byte("名称,下次到期,周期\n严格模式账单,2026-12-01,月度\n坏行,,月度\n")
	strictRes, err := bill.NewService(testDB).Import(ctx, strictCSV, "strict.csv", "strict", session)
	require.NoError(t, err)
	assert.Equal(t, 0, strictRes.Success, "严格模式下有错误行不应写入")
	var strictRows []model.BillItem
	require.NoError(t, testDB.WithContext(tenant.WithIgnore(ctx)).
		Where("tenant_id = ? AND name = ?", tenantID, "严格模式账单").Find(&strictRows).Error)
	assert.Empty(t, strictRows)
}
