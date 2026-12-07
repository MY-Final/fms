package notify

import "context"

// Event 是可订阅的管理员通知事件，与旧 NotificationEvent 一致。
type Event string

const (
	EventUserRegistered        Event = "USER_REGISTERED"
	EventPasswordReset         Event = "PASSWORD_RESET"
	EventAssetExpiring         Event = "ASSET_EXPIRING"
	EventSubscriptionExpiring  Event = "SUBSCRIPTION_EXPIRING"
	EventBillDue               Event = "BILL_DUE"
	EventOperatingCostExpiring Event = "OPERATING_COST_EXPIRING"
	EventMedicalFollowUp       Event = "MEDICAL_FOLLOW_UP"
	EventCustomReminder        Event = "CUSTOM_REMINDER"
	EventSyncFailed            Event = "SYNC_FAILED"
	// EventInventoryLow 上游余额/库存低于阈值，或按消耗速度可支撑天数不足。
	EventInventoryLow Event = "INVENTORY_LOW"
)

// Notifier 由通知服务实现；注册、改密只依赖这个接口，失败不影响主流程。
type Notifier interface {
	NotifyEvent(ctx context.Context, event Event, title, message string)
}
