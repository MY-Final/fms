package medical

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestNormalizers(t *testing.T) {
	vt, ok := normalizeVisitType("outpatient")
	assert.True(t, ok)
	assert.Equal(t, "OUTPATIENT", vt)

	_, ok = normalizeVisitType("INVALID")
	assert.False(t, ok)

	rs, ok := normalizeReimburseStatus("pending")
	assert.True(t, ok)
	assert.Equal(t, "PENDING", rs)

	_, ok = normalizeReimburseStatus("UNKNOWN")
	assert.False(t, ok)

	vis, ok := normalizeVisibility("private")
	assert.True(t, ok)
	assert.Equal(t, "PRIVATE", vis)

	_, ok = normalizeVisibility("PUBLIC")
	assert.False(t, ok)

	ft, ok := normalizeFeeType("medicine")
	assert.True(t, ok)
	assert.Equal(t, "MEDICINE", ft)

	_, ok = normalizeFeeType("BAD")
	assert.False(t, ok)

	assert.Equal(t, "SELF", normalizeRelation(""))
	assert.Equal(t, "PARENT", normalizeRelation("parent"))
	assert.Equal(t, "UNKNOWN", normalizeBloodType(""))
	assert.Equal(t, "AB", normalizeBloodType("ab"))
}

func TestCalcBMIAndLabel(t *testing.T) {
	h := decimal.NewFromFloat(175)
	bmi := calcBMI(decimal.NewFromFloat(70), &h)
	assert.True(t, bmi.Valid)
	assert.Equal(t, "22.9", bmi.Decimal.String())
	assert.Equal(t, "正常", bmiLabel(bmi.Decimal))

	assert.Equal(t, "偏瘦", bmiLabel(decimal.NewFromFloat(18.0)))
	assert.Equal(t, "超重", bmiLabel(decimal.NewFromFloat(25.5)))
	assert.Equal(t, "肥胖", bmiLabel(decimal.NewFromFloat(29.0)))
}
