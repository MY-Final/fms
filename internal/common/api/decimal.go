package api

import (
	"strings"

	"github.com/shopspring/decimal"
)

// Decimal 用于 VO：JSON 输出裸数字，兼容旧 Java BigDecimal 的数值语义。
// 数据库和计算仍使用 shopspring/decimal，不做 float 转换。
type Decimal struct{ decimal.Decimal }

func Dec(value decimal.Decimal) Decimal { return Decimal{Decimal: value} }

func DecPtr(value *decimal.Decimal) *Decimal {
	if value == nil {
		return nil
	}
	return &Decimal{Decimal: *value}
}

func DecNull(value decimal.NullDecimal) *Decimal {
	if !value.Valid {
		return nil
	}
	return &Decimal{Decimal: value.Decimal}
}

func (d Decimal) MarshalJSON() ([]byte, error) {
	return []byte(d.Decimal.String()), nil
}

func (d *Decimal) UnmarshalJSON(data []byte) error {
	text := strings.TrimSpace(string(data))
	if text == "" || text == "null" {
		d.Decimal = decimal.Zero
		return nil
	}
	text = strings.Trim(text, `"`)
	value, err := decimal.NewFromString(text)
	if err != nil {
		return err
	}
	d.Decimal = value
	return nil
}

func (d Decimal) IsZero() bool { return d.Decimal.IsZero() }
