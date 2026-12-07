package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// 所有表结构以 docs/legacy/schema.sql 为准。禁止 AutoMigrate。
// 主键由统一 GORM create callback 生成雪花 ID；金额/数量一律 decimal。

type Base struct {
	ID         int64     `gorm:"column:id;primaryKey"`
	CreateBy   int64     `gorm:"column:create_by"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime"`
	UpdateBy   int64     `gorm:"column:update_by"`
	UpdateTime time.Time `gorm:"column:update_time;autoUpdateTime"`
	Deleted    int8      `gorm:"column:deleted"`
}

type SysTenant struct {
	Base
	TenantCode   string     `gorm:"column:tenant_code"`
	TenantName   string     `gorm:"column:tenant_name"`
	OwnerUserID  *int64     `gorm:"column:owner_user_id"`
	ContactName  *string    `gorm:"column:contact_name"`
	ContactPhone *string    `gorm:"column:contact_phone"`
	Status       int8       `gorm:"column:status"`
	ExpireTime   *time.Time `gorm:"column:expire_time"`
	Sort         int        `gorm:"column:sort"`
	Remark       *string    `gorm:"column:remark"`
}

func (SysTenant) TableName() string { return "sys_tenant" }

type SysUser struct {
	Base
	Username        string     `gorm:"column:username"`
	Password        string     `gorm:"column:password"`
	Nickname        string     `gorm:"column:nickname"`
	RealName        *string    `gorm:"column:real_name"`
	Phone           *string    `gorm:"column:phone"`
	Email           *string    `gorm:"column:email"`
	EmailVerifiedAt *time.Time `gorm:"column:email_verified_at"`
	Avatar          *string    `gorm:"column:avatar"`
	Gender          int8       `gorm:"column:gender"`
	Status          int8       `gorm:"column:status"`
	IsPlatformAdmin int8       `gorm:"column:is_platform_admin"`
	LastLoginTime   *time.Time `gorm:"column:last_login_time"`
	LastLoginIP     *string    `gorm:"column:last_login_ip"`
	PwdUpdateTime   *time.Time `gorm:"column:pwd_update_time"`
	Remark          *string    `gorm:"column:remark"`
}

func (SysUser) TableName() string { return "sys_user" }

type SysUserTenant struct {
	ID               int64      `gorm:"column:id;primaryKey"`
	TenantID         int64      `gorm:"column:tenant_id"`
	UserID           int64      `gorm:"column:user_id"`
	NicknameInTenant *string    `gorm:"column:nickname_in_tenant"`
	Status           int8       `gorm:"column:status"`
	JoinTime         time.Time  `gorm:"column:join_time"`
	LastActiveTime   *time.Time `gorm:"column:last_active_time"`
	CreateBy         int64      `gorm:"column:create_by"`
	CreateTime       time.Time  `gorm:"column:create_time;autoCreateTime"`
	UpdateBy         int64      `gorm:"column:update_by"`
	UpdateTime       time.Time  `gorm:"column:update_time;autoUpdateTime"`
}

func (SysUserTenant) TableName() string { return "sys_user_tenant" }

type SysLoginLog struct {
	ID         int64     `gorm:"column:id;primaryKey"`
	TenantID   *int64    `gorm:"column:tenant_id"`
	UserID     *int64    `gorm:"column:user_id"`
	Username   string    `gorm:"column:username"`
	LoginType  string    `gorm:"column:login_type"`
	Success    int8      `gorm:"column:success"`
	Message    *string   `gorm:"column:message"`
	IP         *string   `gorm:"column:ip"`
	IPLocation *string   `gorm:"column:ip_location"`
	UserAgent  *string   `gorm:"column:user_agent"`
	LoginTime  time.Time `gorm:"column:login_time"`
}

func (SysLoginLog) TableName() string { return "sys_login_log" }

type SysTenantInvite struct {
	Base
	TenantID   int64     `gorm:"column:tenant_id"`
	InviteCode string    `gorm:"column:invite_code"`
	RoleID     int64     `gorm:"column:role_id"`
	MaxUses    int       `gorm:"column:max_uses"`
	UsedCount  int       `gorm:"column:used_count"`
	ExpireTime time.Time `gorm:"column:expire_time"`
	Status     int8      `gorm:"column:status"`
	Remark     *string   `gorm:"column:remark"`
}

func (SysTenantInvite) TableName() string { return "sys_tenant_invite" }

type SysPermission struct {
	Base
	PermCode string  `gorm:"column:perm_code"`
	PermName string  `gorm:"column:perm_name"`
	Module   string  `gorm:"column:module"`
	PermType string  `gorm:"column:perm_type"`
	ParentID int64   `gorm:"column:parent_id"`
	Sort     int     `gorm:"column:sort"`
	Status   int8    `gorm:"column:status"`
	Remark   *string `gorm:"column:remark"`
}

func (SysPermission) TableName() string { return "sys_permission" }

type SysRole struct {
	Base
	TenantID  int64   `gorm:"column:tenant_id"`
	RoleCode  string  `gorm:"column:role_code"`
	RoleName  string  `gorm:"column:role_name"`
	DataScope string  `gorm:"column:data_scope"`
	IsSystem  int8    `gorm:"column:is_system"`
	Sort      int     `gorm:"column:sort"`
	Status    int8    `gorm:"column:status"`
	Remark    *string `gorm:"column:remark"`
}

func (SysRole) TableName() string { return "sys_role" }

type SysRolePermission struct {
	ID         int64     `gorm:"column:id;primaryKey"`
	TenantID   int64     `gorm:"column:tenant_id"`
	RoleID     int64     `gorm:"column:role_id"`
	PermID     int64     `gorm:"column:perm_id"`
	CreateBy   int64     `gorm:"column:create_by"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime"`
}

func (SysRolePermission) TableName() string { return "sys_role_permission" }

type SysUserTenantRole struct {
	ID         int64     `gorm:"column:id;primaryKey"`
	TenantID   int64     `gorm:"column:tenant_id"`
	UserID     int64     `gorm:"column:user_id"`
	RoleID     int64     `gorm:"column:role_id"`
	CreateBy   int64     `gorm:"column:create_by"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime"`
}

func (SysUserTenantRole) TableName() string { return "sys_user_tenant_role" }

type AssetCategory struct {
	Base
	TenantID int64   `gorm:"column:tenant_id"`
	ParentID int64   `gorm:"column:parent_id"`
	Name     string  `gorm:"column:name"`
	Code     *string `gorm:"column:code"`
	Level    int8    `gorm:"column:level"`
	Path     string  `gorm:"column:path"`
	Icon     *string `gorm:"column:icon"`
	Sort     int     `gorm:"column:sort"`
	Remark   *string `gorm:"column:remark"`
}

func (AssetCategory) TableName() string { return "asset_category" }

type AssetLocation struct {
	Base
	TenantID int64   `gorm:"column:tenant_id"`
	ParentID int64   `gorm:"column:parent_id"`
	Name     string  `gorm:"column:name"`
	Level    int8    `gorm:"column:level"`
	Path     string  `gorm:"column:path"`
	Sort     int     `gorm:"column:sort"`
	Remark   *string `gorm:"column:remark"`
}

func (AssetLocation) TableName() string { return "asset_location" }

type AssetItem struct {
	Base
	TenantID        int64               `gorm:"column:tenant_id"`
	AssetCode       *string             `gorm:"column:asset_code"`
	Kind            string              `gorm:"column:kind"`
	CategoryID      int64               `gorm:"column:category_id"`
	LocationID      int64               `gorm:"column:location_id"`
	Name            string              `gorm:"column:name"`
	SearchPinyin    *string             `gorm:"column:search_pinyin"`
	SearchInitials  *string             `gorm:"column:search_initials"`
	Brand           *string             `gorm:"column:brand"`
	Model           *string             `gorm:"column:model"`
	Spec            *string             `gorm:"column:spec"`
	Barcode         *string             `gorm:"column:barcode"`
	SN              *string             `gorm:"column:sn"`
	Unit            string              `gorm:"column:unit"`
	Quantity        decimal.Decimal     `gorm:"column:quantity"`
	WarnQuantity    decimal.NullDecimal `gorm:"column:warn_quantity"`
	PurchaseDate    *time.Time          `gorm:"column:purchase_date"`
	PurchasePrice   decimal.NullDecimal `gorm:"column:purchase_price"`
	Currency        string              `gorm:"column:currency"`
	PurchaseChannel *string             `gorm:"column:purchase_channel"`
	CurrentValue    decimal.NullDecimal `gorm:"column:current_value"`
	WarrantyEnd     *time.Time          `gorm:"column:warranty_end"`
	ExpireDate      *time.Time          `gorm:"column:expire_date"`
	Status          string              `gorm:"column:status"`
	OwnerUserID     *int64              `gorm:"column:owner_user_id"`
	CoverURL        *string             `gorm:"column:cover_url"`
	Tags            *string             `gorm:"column:tags"`
	Attrs           *string             `gorm:"column:attrs"`
	Remark          *string             `gorm:"column:remark"`
	Version         int                 `gorm:"column:version"`
}

func (AssetItem) TableName() string { return "asset_item" }

type AssetStockLog struct {
	ID             int64               `gorm:"column:id;primaryKey"`
	TenantID       int64               `gorm:"column:tenant_id"`
	ItemID         int64               `gorm:"column:item_id"`
	BizType        string              `gorm:"column:biz_type"`
	ChangeQuantity decimal.Decimal     `gorm:"column:change_quantity"`
	BeforeQuantity decimal.Decimal     `gorm:"column:before_quantity"`
	AfterQuantity  decimal.Decimal     `gorm:"column:after_quantity"`
	BeforeStatus   *string             `gorm:"column:before_status"`
	AfterStatus    *string             `gorm:"column:after_status"`
	UnitPrice      decimal.NullDecimal `gorm:"column:unit_price"`
	Amount         decimal.NullDecimal `gorm:"column:amount"`
	OperUserID     *int64              `gorm:"column:oper_user_id"`
	OperTime       time.Time           `gorm:"column:oper_time"`
	TargetUserID   *int64              `gorm:"column:target_user_id"`
	RefType        *string             `gorm:"column:ref_type"`
	RefID          *int64              `gorm:"column:ref_id"`
	Remark         *string             `gorm:"column:remark"`
	CreateBy       int64               `gorm:"column:create_by"`
	CreateTime     time.Time           `gorm:"column:create_time;autoCreateTime"`
}

func (AssetStockLog) TableName() string { return "asset_stock_log" }

type AssetAttachment struct {
	Base
	TenantID        int64   `gorm:"column:tenant_id"`
	BizType         string  `gorm:"column:biz_type"`
	BizID           int64   `gorm:"column:biz_id"`
	FileName        string  `gorm:"column:file_name"`
	FileKey         string  `gorm:"column:file_key"`
	FileURL         *string `gorm:"column:file_url"`
	FileSize        int64   `gorm:"column:file_size"`
	ContentType     *string `gorm:"column:content_type"`
	FileMD5         *string `gorm:"column:file_md5"`
	Sort            int     `gorm:"column:sort"`
	Remark          *string `gorm:"column:remark"`
	StorageProvider string  `gorm:"column:storage_provider"`
	Bucket          *string `gorm:"column:bucket"`
}

func (AssetAttachment) TableName() string { return "asset_attachment" }

type AssetUploadSession struct {
	Base
	TenantID        int64     `gorm:"column:tenant_id"`
	BizType         string    `gorm:"column:biz_type"`
	BizID           int64     `gorm:"column:biz_id"`
	FileName        string    `gorm:"column:file_name"`
	FileSize        int64     `gorm:"column:file_size"`
	ContentType     *string   `gorm:"column:content_type"`
	FileMD5         string    `gorm:"column:file_md5"`
	StorageProvider string    `gorm:"column:storage_provider"`
	Bucket          *string   `gorm:"column:bucket"`
	PartSize        int64     `gorm:"column:part_size"`
	TotalParts      int       `gorm:"column:total_parts"`
	PartPrefix      string    `gorm:"column:part_prefix"`
	FinalFileKey    string    `gorm:"column:final_file_key"`
	Status          string    `gorm:"column:status"`
	AttachmentID    *int64    `gorm:"column:attachment_id"`
	ExpireTime      time.Time `gorm:"column:expire_time"`
}

func (AssetUploadSession) TableName() string { return "asset_upload_session" }

type AssetUploadPart struct {
	ID         int64     `gorm:"column:id;primaryKey"`
	TenantID   int64     `gorm:"column:tenant_id"`
	SessionID  int64     `gorm:"column:session_id"`
	PartNumber int       `gorm:"column:part_number"`
	PartSize   int64     `gorm:"column:part_size"`
	CreateTime time.Time `gorm:"column:create_time;autoCreateTime"`
}

func (AssetUploadPart) TableName() string { return "asset_upload_part" }

type SubscriptionItem struct {
	Base
	TenantID       int64           `gorm:"column:tenant_id"`
	Name           string          `gorm:"column:name"`
	Vendor         string          `gorm:"column:vendor"`
	Category       string          `gorm:"column:category"`
	Plan           *string         `gorm:"column:plan"`
	AccountLabel   *string         `gorm:"column:account_label"`
	OwnerName      *string         `gorm:"column:owner_name"`
	BillingCycle   string          `gorm:"column:billing_cycle"`
	Price          decimal.Decimal `gorm:"column:price"`
	Currency       string          `gorm:"column:currency"`
	ExchangeRate   decimal.Decimal `gorm:"column:exchange_rate"`
	Fee            decimal.Decimal `gorm:"column:fee"`
	StartDate      time.Time       `gorm:"column:start_date"`
	EndDate        *time.Time      `gorm:"column:end_date"`
	AutoRenew      int8            `gorm:"column:auto_renew"`
	Status         string          `gorm:"column:status"`
	PaymentChannel *string         `gorm:"column:payment_channel"`
	RemindDays     int             `gorm:"column:remind_days"`
	Seats          int             `gorm:"column:seats"`
	Website        *string         `gorm:"column:website"`
	Tags           *string         `gorm:"column:tags"`
	Remark         *string         `gorm:"column:remark"`
	Version        int             `gorm:"column:version"`
}

func (SubscriptionItem) TableName() string { return "subscription_item" }

type SubscriptionPayment struct {
	Base
	TenantID       int64           `gorm:"column:tenant_id"`
	SubscriptionID int64           `gorm:"column:subscription_id"`
	Amount         decimal.Decimal `gorm:"column:amount"`
	Currency       string          `gorm:"column:currency"`
	ExchangeRate   decimal.Decimal `gorm:"column:exchange_rate"`
	Fee            decimal.Decimal `gorm:"column:fee"`
	AmountCNY      decimal.Decimal `gorm:"column:amount_cny"`
	PaidDate       time.Time       `gorm:"column:paid_date"`
	PeriodStart    *time.Time      `gorm:"column:period_start"`
	PeriodEnd      *time.Time      `gorm:"column:period_end"`
	PaymentChannel *string         `gorm:"column:payment_channel"`
	TransactionNo  *string         `gorm:"column:transaction_no"`
	Remark         *string         `gorm:"column:remark"`
}

func (SubscriptionPayment) TableName() string { return "subscription_payment" }

type SysDictItem struct {
	Base
	TenantID  int64   `gorm:"column:tenant_id"`
	DictType  string  `gorm:"column:dict_type"`
	ItemValue string  `gorm:"column:item_value"`
	ItemLabel string  `gorm:"column:item_label"`
	Color     *string `gorm:"column:color"`
	Sort      int     `gorm:"column:sort"`
	Status    int8    `gorm:"column:status"`
	IsSystem  int8    `gorm:"column:is_system"`
	Remark    *string `gorm:"column:remark"`
}

func (SysDictItem) TableName() string { return "sys_dict_item" }

type SysOperationLog struct {
	ID             int64     `gorm:"column:id;primaryKey"`
	TenantID       int64     `gorm:"column:tenant_id"`
	UserID         *int64    `gorm:"column:user_id"`
	Username       *string   `gorm:"column:username"`
	Module         string    `gorm:"column:module"`
	Action         string    `gorm:"column:action"`
	Method         string    `gorm:"column:method"`
	Path           string    `gorm:"column:path"`
	IP             *string   `gorm:"column:ip"`
	UserAgent      *string   `gorm:"column:user_agent"`
	RequestSummary *string   `gorm:"column:request_summary"`
	Success        int8      `gorm:"column:success"`
	ErrorMessage   *string   `gorm:"column:error_message"`
	DurationMS     int       `gorm:"column:duration_ms"`
	OperTime       time.Time `gorm:"column:oper_time"`
	CreateBy       int64     `gorm:"column:create_by"`
	CreateTime     time.Time `gorm:"column:create_time;autoCreateTime"`
}

func (SysOperationLog) TableName() string { return "sys_operation_log" }

type SysMailConfig struct {
	Base
	Enabled            int8    `gorm:"column:enabled"`
	Provider           string  `gorm:"column:provider"`
	FromAddress        string  `gorm:"column:from_address"`
	ReplyTo            *string `gorm:"column:reply_to"`
	APIKey             *string `gorm:"column:api_key"`
	BaseURL            string  `gorm:"column:base_url"`
	DailyLimit         int     `gorm:"column:daily_limit"`
	PerEmailDailyLimit int     `gorm:"column:per_email_daily_limit"`
	PerIPDailyLimit    int     `gorm:"column:per_ip_daily_limit"`
	CooldownSeconds    int     `gorm:"column:cooldown_seconds"`
	CodeTTLSeconds     int     `gorm:"column:code_ttl_seconds"`
	MaxAttempts        int     `gorm:"column:max_attempts"`
}

func (SysMailConfig) TableName() string { return "sys_mail_config" }

type SysNotificationConfig struct {
	Base
	EmailEnabled     int8    `gorm:"column:email_enabled"`
	NotifyEmail      *string `gorm:"column:notify_email"`
	ReminderDays     int     `gorm:"column:reminder_days"`
	GotifyEnabled    int8    `gorm:"column:gotify_enabled"`
	GotifyURL        *string `gorm:"column:gotify_url"`
	GotifyToken      *string `gorm:"column:gotify_token"`
	GotifyPriority   int     `gorm:"column:gotify_priority"`
	WecomEnabled     int8    `gorm:"column:wecom_enabled"`
	WecomWebhook     *string `gorm:"column:wecom_webhook"`
	TelegramEnabled  int8    `gorm:"column:telegram_enabled"`
	TelegramBotToken *string `gorm:"column:telegram_bot_token"`
	TelegramChatID   *string `gorm:"column:telegram_chat_id"`
	BarkEnabled      int8    `gorm:"column:bark_enabled"`
	BarkURL          *string `gorm:"column:bark_url"`
	BarkDeviceKey    *string `gorm:"column:bark_device_key"`
	NtfyEnabled      int8    `gorm:"column:ntfy_enabled"`
	NtfyServer       *string `gorm:"column:ntfy_server"`
	NtfyTopic        *string `gorm:"column:ntfy_topic"`
	NtfyToken        *string `gorm:"column:ntfy_token"`
	WebhookEnabled   int8    `gorm:"column:webhook_enabled"`
	WebhookURL       *string `gorm:"column:webhook_url"`
	WebhookSecret    *string `gorm:"column:webhook_secret"`
}

func (SysNotificationConfig) TableName() string { return "sys_notification_config" }

type SysNotificationRule struct {
	Base
	EventType string `gorm:"column:event_type"`
	Channel   string `gorm:"column:channel"`
	Enabled   int8   `gorm:"column:enabled"`
}

func (SysNotificationRule) TableName() string { return "sys_notification_rule" }

type SysInboxNotification struct {
	Base
	TenantID  int64      `gorm:"column:tenant_id"`
	UserID    int64      `gorm:"column:user_id"`
	EventType string     `gorm:"column:event_type"`
	Title     string     `gorm:"column:title"`
	Content   string     `gorm:"column:content"`
	BizType   *string    `gorm:"column:biz_type"`
	BizID     *int64     `gorm:"column:biz_id"`
	ReadAt    *time.Time `gorm:"column:read_at"`
}

func (SysInboxNotification) TableName() string { return "sys_inbox_notification" }

type SysCustomReminder struct {
	Base
	TenantID      int64      `gorm:"column:tenant_id"`
	CreatorUserID int64      `gorm:"column:creator_user_id"`
	Title         string     `gorm:"column:title"`
	Content       string     `gorm:"column:content"`
	NextFireAt    time.Time  `gorm:"column:next_fire_at"`
	RepeatType    string     `gorm:"column:repeat_type"`
	RepeatUntil   *time.Time `gorm:"column:repeat_until"`
	NotifyScope   string     `gorm:"column:notify_scope"`
	Enabled       int8       `gorm:"column:enabled"`
	LastFiredAt   *time.Time `gorm:"column:last_fired_at"`
}

func (SysCustomReminder) TableName() string { return "sys_custom_reminder" }

type NoteItem struct {
	Base
	TenantID int64   `gorm:"column:tenant_id"`
	Title    string  `gorm:"column:title"`
	Content  *string `gorm:"column:content"`
	Pinned   int8    `gorm:"column:pinned"`
}

func (NoteItem) TableName() string { return "note_item" }

type CalendarItem struct {
	Base
	TenantID    int64      `gorm:"column:tenant_id"`
	ItemType    string     `gorm:"column:item_type"`
	Title       string     `gorm:"column:title"`
	Description *string    `gorm:"column:description"`
	StartTime   time.Time  `gorm:"column:start_time"`
	EndTime     *time.Time `gorm:"column:end_time"`
	AllDay      int8       `gorm:"column:all_day"`
	Status      string     `gorm:"column:status"`
	Priority    string     `gorm:"column:priority"`
	Color       *string    `gorm:"column:color"`
}

func (CalendarItem) TableName() string { return "calendar_item" }

type ShoppingItem struct {
	Base
	TenantID    int64           `gorm:"column:tenant_id"`
	Name        string          `gorm:"column:name"`
	CategoryID  int64           `gorm:"column:category_id"`
	Quantity    decimal.Decimal `gorm:"column:quantity"`
	Unit        string          `gorm:"column:unit"`
	Status      string          `gorm:"column:status"`
	Source      string          `gorm:"column:source"`
	AssetID     *int64          `gorm:"column:asset_id"`
	StockedIn   int8            `gorm:"column:stocked_in"`
	StockedAt   *time.Time      `gorm:"column:stocked_at"`
	PurchasedAt *time.Time      `gorm:"column:purchased_at"`
	PurchasedBy *int64          `gorm:"column:purchased_by"`
	Remark      *string         `gorm:"column:remark"`
}

func (ShoppingItem) TableName() string { return "shopping_item" }

type BillItem struct {
	Base
	TenantID       int64               `gorm:"column:tenant_id"`
	Name           string              `gorm:"column:name"`
	Category       string              `gorm:"column:category"`
	Amount         decimal.NullDecimal `gorm:"column:amount"`
	Cycle          string              `gorm:"column:cycle"`
	NextDueDate    time.Time           `gorm:"column:next_due_date"`
	RemindDays     int                 `gorm:"column:remind_days"`
	AutoPay        int8                `gorm:"column:auto_pay"`
	PaymentChannel *string             `gorm:"column:payment_channel"`
	Status         string              `gorm:"column:status"`
	Remark         *string             `gorm:"column:remark"`
}

func (BillItem) TableName() string { return "bill_item" }

type BillPayment struct {
	ID             int64           `gorm:"column:id;primaryKey"`
	TenantID       int64           `gorm:"column:tenant_id"`
	BillID         int64           `gorm:"column:bill_id"`
	BillName       string          `gorm:"column:bill_name"`
	DueDate        time.Time       `gorm:"column:due_date"`
	Amount         decimal.Decimal `gorm:"column:amount"`
	PaidDate       time.Time       `gorm:"column:paid_date"`
	PaymentChannel *string         `gorm:"column:payment_channel"`
	PaidBy         *int64          `gorm:"column:paid_by"`
	Remark         *string         `gorm:"column:remark"`
	CreateBy       int64           `gorm:"column:create_by"`
	CreateTime     time.Time       `gorm:"column:create_time;autoCreateTime"`
}

func (BillPayment) TableName() string { return "bill_payment" }

type RelayRecharge struct {
	Base
	TenantID        int64               `gorm:"column:tenant_id"`
	Platform        string              `gorm:"column:platform"`
	AccountLabel    *string             `gorm:"column:account_label"`
	Amount          decimal.Decimal     `gorm:"column:amount"`
	CreditAmount    decimal.NullDecimal `gorm:"column:credit_amount"`
	CreditCurrency  string              `gorm:"column:credit_currency"`
	PaidTime        time.Time           `gorm:"column:paid_time"`
	PaymentChannel  *string             `gorm:"column:payment_channel"`
	TransactionNo   *string             `gorm:"column:transaction_no"`
	Status          string              `gorm:"column:status"`
	SettlementType  string              `gorm:"column:settlement_type"`
	SettlementMonth *string             `gorm:"column:settlement_month"`
	SettledTime     *time.Time          `gorm:"column:settled_time"`
	Remark          *string             `gorm:"column:remark"`
}

func (RelayRecharge) TableName() string { return "relay_recharge" }

type SiteRevenue struct {
	Base
	TenantID      int64               `gorm:"column:tenant_id"`
	SiteName      string              `gorm:"column:site_name"`
	Source        string              `gorm:"column:source"`
	CustomerName  *string             `gorm:"column:customer_name"`
	Amount        decimal.Decimal     `gorm:"column:amount"`
	QuotaAmount   decimal.NullDecimal `gorm:"column:quota_amount"`
	QuotaCurrency string              `gorm:"column:quota_currency"`
	ReceivedTime  time.Time           `gorm:"column:received_time"`
	PaymentMethod *string             `gorm:"column:payment_method"`
	TradeNo       *string             `gorm:"column:trade_no"`
	Status        string              `gorm:"column:status"`
	Campaign      *string             `gorm:"column:campaign"`
	// SettledTime 是渠道回款结算时间：NULL 表示待结算（兑换码等第三方渠道先记账后回款）。
	SettledTime *time.Time `gorm:"column:settled_time"`
	Remark      *string    `gorm:"column:remark"`
}

func (SiteRevenue) TableName() string { return "site_revenue" }

// RelayCustomer 客户档案：把收入里同一客户的不同写法归并到一个主名下。
type RelayCustomer struct {
	Base
	TenantID int64   `gorm:"column:tenant_id"`
	Name     string  `gorm:"column:name"`
	Aliases  *string `gorm:"column:aliases"`
	Tags     *string `gorm:"column:tags"`
	Remark   *string `gorm:"column:remark"`
	Status   int8    `gorm:"column:status"`
}

func (RelayCustomer) TableName() string { return "relay_customer" }

type SiteCheckinReward struct {
	Base
	TenantID      int64               `gorm:"column:tenant_id"`
	SiteName      string              `gorm:"column:site_name"`
	CheckinDate   time.Time           `gorm:"column:checkin_date"`
	CustomerName  *string             `gorm:"column:customer_name"`
	CheckinCount  int                 `gorm:"column:checkin_count"`
	QuotaAmount   decimal.Decimal     `gorm:"column:quota_amount"`
	QuotaCurrency string              `gorm:"column:quota_currency"`
	RawQuota      *int64              `gorm:"column:raw_quota"`
	EstimatedCost decimal.NullDecimal `gorm:"column:estimated_cost"`
	Remark        *string             `gorm:"column:remark"`
}

func (SiteCheckinReward) TableName() string { return "site_checkin_reward" }

type SiteCheckinDetail struct {
	Base
	TenantID       int64               `gorm:"column:tenant_id"`
	SiteName       string              `gorm:"column:site_name"`
	CheckinDate    time.Time           `gorm:"column:checkin_date"`
	CheckinTime    *time.Time          `gorm:"column:checkin_time"`
	Username       string              `gorm:"column:username"`
	UpstreamUserID *int64              `gorm:"column:upstream_user_id"`
	QuotaAmount    decimal.Decimal     `gorm:"column:quota_amount"`
	QuotaCurrency  string              `gorm:"column:quota_currency"`
	RawQuota       *int64              `gorm:"column:raw_quota"`
	EstimatedCost  decimal.NullDecimal `gorm:"column:estimated_cost"`
	ExternalID     int64               `gorm:"column:external_id"`
}

func (SiteCheckinDetail) TableName() string { return "site_checkin_detail" }

type SiteOperatingCost struct {
	Base
	TenantID     int64           `gorm:"column:tenant_id"`
	CostType     string          `gorm:"column:cost_type"`
	Name         string          `gorm:"column:name"`
	Provider     *string         `gorm:"column:provider"`
	BillingCycle string          `gorm:"column:billing_cycle"`
	Amount       decimal.Decimal `gorm:"column:amount"`
	Currency     string          `gorm:"column:currency"`
	CnyAmount    decimal.Decimal `gorm:"column:cny_amount"`
	PaidDate     time.Time       `gorm:"column:paid_date"`
	ExpireDate   *time.Time      `gorm:"column:expire_date"`
	Status       string          `gorm:"column:status"`
	Remark       *string         `gorm:"column:remark"`
}

func (SiteOperatingCost) TableName() string { return "site_operating_cost" }

type RelaySyncConfig struct {
	Base
	TenantID        int64      `gorm:"column:tenant_id"`
	SiteName        string     `gorm:"column:site_name"`
	Provider        string     `gorm:"column:provider"`
	BaseURL         string     `gorm:"column:base_url"`
	AccessToken     *string    `gorm:"column:access_token"`
	APIUserID       string     `gorm:"column:api_user_id"`
	ExcludedUsers   string     `gorm:"column:excluded_users"`
	AutoSyncEnabled int8       `gorm:"column:auto_sync_enabled"`
	LastSyncAt      *time.Time `gorm:"column:last_sync_at"`
	LastSyncStatus  *string    `gorm:"column:last_sync_status"`
	LastSyncMessage *string    `gorm:"column:last_sync_message"`
}

func (RelaySyncConfig) TableName() string { return "relay_sync_config" }

type RelayPlatformInventory struct {
	Base
	TenantID        int64           `gorm:"column:tenant_id"`
	Platform        string          `gorm:"column:platform"`
	CreditCurrency  string          `gorm:"column:credit_currency"`
	RemainingCredit decimal.Decimal `gorm:"column:remaining_credit"`
	RemainingCny    decimal.Decimal `gorm:"column:remaining_cny"`
	LowThresholdCny decimal.Decimal `gorm:"column:low_threshold_cny"`
	LastCheckedAt   *time.Time      `gorm:"column:last_checked_at"`
	Remark          *string         `gorm:"column:remark"`
}

func (RelayPlatformInventory) TableName() string { return "relay_platform_inventory" }

// RelayDailySnapshot 是每日经营快照，按天固化收入/赠送/充值/运维成本/库存结存。
type RelayDailySnapshot struct {
	Base
	TenantID         int64               `gorm:"column:tenant_id"`
	SnapshotDate     time.Time           `gorm:"column:snapshot_date"`
	RevenueCny       decimal.Decimal     `gorm:"column:revenue_cny"`
	GrantCny         decimal.Decimal     `gorm:"column:grant_cny"`
	RechargeCny      decimal.Decimal     `gorm:"column:recharge_cny"`
	OpexCny          decimal.Decimal     `gorm:"column:opex_cny"`
	InventoryCny     decimal.NullDecimal `gorm:"column:inventory_cny"`
	OrderCount       int                 `gorm:"column:order_count"`
	CustomerCount    int                 `gorm:"column:customer_count"`
	NewCustomerCount int                 `gorm:"column:new_customer_count"`
}

func (RelayDailySnapshot) TableName() string { return "relay_daily_snapshot" }

type MedicalMember struct {
	Base
	TenantID          int64      `gorm:"column:tenant_id"`
	Name              string     `gorm:"column:name"`
	Relation          string     `gorm:"column:relation"`
	BoundUserID       *int64     `gorm:"column:bound_user_id"`
	Gender            int8       `gorm:"column:gender"`
	BirthDate         *time.Time `gorm:"column:birth_date"`
	BloodType         string     `gorm:"column:blood_type"`
	Allergies         *string    `gorm:"column:allergies"`
	ChronicConditions *string    `gorm:"column:chronic_conditions"`
	Remark            *string    `gorm:"column:remark"`
}

func (MedicalMember) TableName() string { return "medical_member" }

type MedicalVisit struct {
	Base
	TenantID         int64           `gorm:"column:tenant_id"`
	MemberID         int64           `gorm:"column:member_id"`
	VisitType        string          `gorm:"column:visit_type"`
	VisitDate        time.Time       `gorm:"column:visit_date"`
	Hospital         string          `gorm:"column:hospital"`
	Department       *string         `gorm:"column:department"`
	Doctor           *string         `gorm:"column:doctor"`
	Diagnosis        *string         `gorm:"column:diagnosis"`
	TreatmentSummary *string         `gorm:"column:treatment_summary"`
	FollowUpDate     *time.Time      `gorm:"column:follow_up_date"`
	RemindDays       int             `gorm:"column:remind_days"`
	TotalAmount      decimal.Decimal `gorm:"column:total_amount"`
	InsuranceAmount  decimal.Decimal `gorm:"column:insurance_amount"`
	SelfPayAmount    decimal.Decimal `gorm:"column:self_pay_amount"`
	CommercialAmount decimal.Decimal `gorm:"column:commercial_amount"`
	ReimburseStatus  string          `gorm:"column:reimburse_status"`
	Visibility       string          `gorm:"column:visibility"`
	Remark           *string         `gorm:"column:remark"`
}

func (MedicalVisit) TableName() string { return "medical_visit" }

type MedicalExpense struct {
	Base
	TenantID     int64           `gorm:"column:tenant_id"`
	MemberID     int64           `gorm:"column:member_id"`
	VisitID      *int64          `gorm:"column:visit_id"`
	FeeType      string          `gorm:"column:fee_type"`
	ItemName     string          `gorm:"column:item_name"`
	Amount       decimal.Decimal `gorm:"column:amount"`
	PayChannel   *string         `gorm:"column:pay_channel"`
	PaidDate     time.Time       `gorm:"column:paid_date"`
	Reimbursable int8            `gorm:"column:reimbursable"`
	Remark       *string         `gorm:"column:remark"`
}

func (MedicalExpense) TableName() string { return "medical_expense" }

type MedicalBodyGoal struct {
	Base
	TenantID       int64               `gorm:"column:tenant_id"`
	MemberID       int64               `gorm:"column:member_id"`
	HeightCM       decimal.NullDecimal `gorm:"column:height_cm"`
	StartWeightKG  decimal.NullDecimal `gorm:"column:start_weight_kg"`
	TargetWeightKG decimal.NullDecimal `gorm:"column:target_weight_kg"`
	TargetDate     *time.Time          `gorm:"column:target_date"`
	Remark         *string             `gorm:"column:remark"`
}

func (MedicalBodyGoal) TableName() string { return "medical_body_goal" }

type MedicalBodyLog struct {
	Base
	TenantID   int64               `gorm:"column:tenant_id"`
	MemberID   int64               `gorm:"column:member_id"`
	RecordDate time.Time           `gorm:"column:record_date"`
	WeightKG   decimal.Decimal     `gorm:"column:weight_kg"`
	BodyFatPct decimal.NullDecimal `gorm:"column:body_fat_pct"`
	WaistCM    decimal.NullDecimal `gorm:"column:waist_cm"`
	BMI        decimal.NullDecimal `gorm:"column:bmi"`
	Remark     *string             `gorm:"column:remark"`
}

func (MedicalBodyLog) TableName() string { return "medical_body_log" }
