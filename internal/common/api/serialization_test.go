package api

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type sampleVO struct {
	ID         ID       `json:"id"`
	TenantID   ID       `json:"tenantId"`
	Total      int64    `json:"total"`
	Quantity   Decimal  `json:"quantity"`
	Amount     *Decimal `json:"amount"`
	CreateTime Time     `json:"createTime"`
	Date       Date     `json:"date"`
	Empty      []string `json:"empty"`
}

func TestIDAndDecimalAndTimeSerialization(t *testing.T) {
	amount := Dec(decimal.RequireFromString("12.30"))
	vo := sampleVO{
		ID: 2126265351380537344, TenantID: 1, Total: 3,
		Quantity:   Dec(decimal.RequireFromString("2.500")),
		Amount:     &amount,
		CreateTime: Time{Time: time.Date(2026, 11, 27, 18, 42, 18, 0, time.Local)},
		Date:       Date{Time: time.Date(2026, 11, 27, 0, 0, 0, 0, time.Local)},
		Empty:      []string{},
	}
	data, err := json.Marshal(vo)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"id":"2126265351380537344",
		"tenantId":"1",
		"total":3,
		"quantity":2.5,
		"amount":12.3,
		"createTime":"2026-11-27 18:42:18",
		"date":"2026-11-27",
		"empty":[]
	}`, string(data))
}

func TestIDAcceptsStringAndNumber(t *testing.T) {
	var first sampleVO
	require.NoError(t, json.Unmarshal([]byte(`{"id":"123","tenantId":456,"quantity":"2.500","amount":null}`), &first))
	assert.Equal(t, ID(123), first.ID)
	assert.Equal(t, ID(456), first.TenantID)
	assert.Equal(t, "2.5", first.Quantity.Decimal.String())
	assert.Nil(t, first.Amount)
}

func TestPageResultEmptyRecordsAndNumericCounts(t *testing.T) {
	page := NewPageResult([]string{}, 0, 1, 20)
	data, err := json.Marshal(page)
	require.NoError(t, err)
	assert.JSONEq(t, `{"records":[],"total":0,"current":1,"size":20,"pages":0}`, string(data))

	page = NewPageResult([]string{"a", "b"}, 21, 2, 10)
	data, err = json.Marshal(page)
	require.NoError(t, err)
	assert.JSONEq(t, `{"records":["a","b"],"total":21,"current":2,"size":10,"pages":3}`, string(data))
}

func TestTimeAcceptsIsoAndDateTime(t *testing.T) {
	var value Time
	require.NoError(t, json.Unmarshal([]byte(`"2026-11-27 08:09:10"`), &value))
	assert.Equal(t, "2026-11-27 08:09:10", value.Format(DateTimeLayout))
	require.NoError(t, json.Unmarshal([]byte(`"2026-11-27T08:09:10"`), &value))
	assert.Equal(t, "2026-11-27 08:09:10", value.Format(DateTimeLayout))
}

func TestResultShape(t *testing.T) {
	result := Result{Code: 0, Message: "成功", Data: nil, Timestamp: 123, TraceID: "abc"}
	data, err := json.Marshal(result)
	require.NoError(t, err)
	assert.JSONEq(t, `{"code":0,"message":"成功","data":null,"timestamp":123,"traceId":"abc"}`, string(data))
}
