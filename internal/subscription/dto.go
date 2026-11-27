package subscription

import (
	"fms-go/internal/common/api"

	"github.com/shopspring/decimal"
)

type ItemCreateDTO struct {
	Name           string           `json:"name"`
	Vendor         string           `json:"vendor"`
	Category       string           `json:"category"`
	Plan           string           `json:"plan"`
	AccountLabel   string           `json:"accountLabel"`
	OwnerName      string           `json:"ownerName"`
	BillingCycle   string           `json:"billingCycle"`
	Price          *decimal.Decimal `json:"price"`
	Currency       string           `json:"currency"`
	ExchangeRate   *decimal.Decimal `json:"exchangeRate"`
	Fee            *decimal.Decimal `json:"fee"`
	StartDate      *api.Date        `json:"startDate"`
	EndDate        *api.Date        `json:"endDate"`
	AutoRenew      *bool            `json:"autoRenew"`
	Status         string           `json:"status"`
	PaymentChannel string           `json:"paymentChannel"`
	RemindDays     *int             `json:"remindDays"`
	Seats          *int             `json:"seats"`
	Website        string           `json:"website"`
	Tags           string           `json:"tags"`
	Remark         string           `json:"remark"`
	RecordPayment  *bool            `json:"recordPayment"`
}

type ItemUpdateDTO struct {
	Name           string           `json:"name"`
	Vendor         string           `json:"vendor"`
	Category       string           `json:"category"`
	Plan           string           `json:"plan"`
	AccountLabel   string           `json:"accountLabel"`
	OwnerName      string           `json:"ownerName"`
	BillingCycle   string           `json:"billingCycle"`
	Price          *decimal.Decimal `json:"price"`
	Currency       string           `json:"currency"`
	ExchangeRate   *decimal.Decimal `json:"exchangeRate"`
	Fee            *decimal.Decimal `json:"fee"`
	StartDate      *api.Date        `json:"startDate"`
	EndDate        *api.Date        `json:"endDate"`
	AutoRenew      *bool            `json:"autoRenew"`
	Status         string           `json:"status"`
	PaymentChannel string           `json:"paymentChannel"`
	RemindDays     *int             `json:"remindDays"`
	Seats          *int             `json:"seats"`
	Website        string           `json:"website"`
	Tags           string           `json:"tags"`
	Remark         string           `json:"remark"`
}

type ItemQueryDTO struct {
	Keyword      string `json:"keyword"`
	Category     string `json:"category"`
	Status       string `json:"status"`
	BillingCycle string `json:"billingCycle"`
	AutoRenew    *bool  `json:"autoRenew"`
	SortBy       string `json:"sortBy"`
	SortOrder    string `json:"sortOrder"`
}

type StatusUpdateDTO struct {
	Status string `json:"status"`
}

type RenewDTO struct {
	Amount         *decimal.Decimal `json:"amount"`
	Currency       string           `json:"currency"`
	ExchangeRate   *decimal.Decimal `json:"exchangeRate"`
	Fee            *decimal.Decimal `json:"fee"`
	PaidDate       *api.Date        `json:"paidDate"`
	PaymentChannel string           `json:"paymentChannel"`
	Remark         string           `json:"remark"`
}

type PaymentCreateDTO struct {
	SubscriptionID *api.ID          `json:"subscriptionId"`
	Amount         *decimal.Decimal `json:"amount"`
	Currency       string           `json:"currency"`
	ExchangeRate   *decimal.Decimal `json:"exchangeRate"`
	Fee            *decimal.Decimal `json:"fee"`
	PaidDate       *api.Date        `json:"paidDate"`
	PeriodStart    *api.Date        `json:"periodStart"`
	PeriodEnd      *api.Date        `json:"periodEnd"`
	PaymentChannel string           `json:"paymentChannel"`
	TransactionNo  string           `json:"transactionNo"`
	Remark         string           `json:"remark"`
}

type PaymentUpdateDTO struct {
	Amount         *decimal.Decimal `json:"amount"`
	Currency       string           `json:"currency"`
	ExchangeRate   *decimal.Decimal `json:"exchangeRate"`
	Fee            *decimal.Decimal `json:"fee"`
	PaidDate       *api.Date        `json:"paidDate"`
	PeriodStart    *api.Date        `json:"periodStart"`
	PeriodEnd      *api.Date        `json:"periodEnd"`
	PaymentChannel string           `json:"paymentChannel"`
	TransactionNo  string           `json:"transactionNo"`
	Remark         string           `json:"remark"`
}

type PaymentQueryDTO struct {
	Keyword        string    `json:"keyword"`
	SubscriptionID *api.ID   `json:"subscriptionId"`
	FromDate       *api.Date `json:"fromDate"`
	ToDate         *api.Date `json:"toDate"`
	SortBy         string    `json:"sortBy"`
	SortOrder      string    `json:"sortOrder"`
}

type ItemVO struct {
	ID              api.ID      `json:"id"`
	Name            string      `json:"name"`
	Vendor          string      `json:"vendor"`
	Category        string      `json:"category"`
	Plan            *string     `json:"plan"`
	AccountLabel    *string     `json:"accountLabel"`
	OwnerName       *string     `json:"ownerName"`
	BillingCycle    string      `json:"billingCycle"`
	Price           api.Decimal `json:"price"`
	Currency        string      `json:"currency"`
	ExchangeRate    api.Decimal `json:"exchangeRate"`
	Fee             api.Decimal `json:"fee"`
	MonthlyCostCNY  api.Decimal `json:"monthlyCostCny"`
	YearlyCostCNY   api.Decimal `json:"yearlyCostCny"`
	StartDate       api.Date    `json:"startDate"`
	EndDate         *api.Date   `json:"endDate"`
	DaysLeft        *int64      `json:"daysLeft"`
	AutoRenew       bool        `json:"autoRenew"`
	Status          string      `json:"status"`
	EffectiveStatus string      `json:"effectiveStatus"`
	PaymentChannel  *string     `json:"paymentChannel"`
	RemindDays      int         `json:"remindDays"`
	Seats           int         `json:"seats"`
	Website         *string     `json:"website"`
	Tags            *string     `json:"tags"`
	Remark          *string     `json:"remark"`
	CreateTime      api.Time    `json:"createTime"`
	UpdateTime      api.Time    `json:"updateTime"`
}

type PaymentVO struct {
	ID                 api.ID      `json:"id"`
	SubscriptionID     api.ID      `json:"subscriptionId"`
	SubscriptionName   *string     `json:"subscriptionName"`
	SubscriptionVendor *string     `json:"subscriptionVendor"`
	Amount             api.Decimal `json:"amount"`
	Currency           string      `json:"currency"`
	ExchangeRate       api.Decimal `json:"exchangeRate"`
	Fee                api.Decimal `json:"fee"`
	AmountCNY          api.Decimal `json:"amountCny"`
	PaidDate           api.Date    `json:"paidDate"`
	PeriodStart        *api.Date   `json:"periodStart"`
	PeriodEnd          *api.Date   `json:"periodEnd"`
	PaymentChannel     *string     `json:"paymentChannel"`
	TransactionNo      *string     `json:"transactionNo"`
	Remark             *string     `json:"remark"`
	CreateTime         api.Time    `json:"createTime"`
}

type CategorySpendVO struct {
	Category       string      `json:"category"`
	Count          int64       `json:"count"`
	MonthlyCostCNY api.Decimal `json:"monthlyCostCny"`
}

type UpcomingRenewalVO struct {
	ID         api.ID      `json:"id"`
	Name       string      `json:"name"`
	Vendor     string      `json:"vendor"`
	EndDate    api.Date    `json:"endDate"`
	DaysLeft   int64       `json:"daysLeft"`
	Price      api.Decimal `json:"price"`
	Currency   string      `json:"currency"`
	AutoRenew  bool        `json:"autoRenew"`
	RemindDays int         `json:"remindDays"`
}

type StatsVO struct {
	TotalCount      int64               `json:"totalCount"`
	ActiveCount     int64               `json:"activeCount"`
	PausedCount     int64               `json:"pausedCount"`
	CancelledCount  int64               `json:"cancelledCount"`
	ExpiringCount   int64               `json:"expiringCount"`
	UpcomingCount   int64               `json:"upcomingCount"`
	MonthlyCostCNY  api.Decimal         `json:"monthlyCostCny"`
	YearlyCostCNY   api.Decimal         `json:"yearlyCostCny"`
	ThisYearPaidCNY api.Decimal         `json:"thisYearPaidCny"`
	TotalPaidCNY    api.Decimal         `json:"totalPaidCny"`
	PaymentCount    int64               `json:"paymentCount"`
	CategorySpend   []CategorySpendVO   `json:"categorySpend"`
	Upcoming        []UpcomingRenewalVO `json:"upcoming"`
}
