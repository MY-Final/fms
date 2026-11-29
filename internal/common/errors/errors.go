package errors

import "fmt"

// ErrorCode 与旧后端 ErrorCode.java 一一对应，数字和默认文案都不允许改动。
type ErrorCode struct {
	Code    int
	Message string
}

func (e ErrorCode) Error() string { return fmt.Sprintf("%d:%s", e.Code, e.Message) }

var (
	Success           = ErrorCode{0, "成功"}
	ParamError        = ErrorCode{1000, "参数校验失败"}
	Unauthorized      = ErrorCode{1001, "未登录或登录已过期"}
	Forbidden         = ErrorCode{1002, "没有操作权限"}
	RepeatSubmit      = ErrorCode{1003, "操作过于频繁，请稍后再试"}
	ResourceNotFound  = ErrorCode{404, "请求的资源不存在"}
	UserNotFound      = ErrorCode{2101, "用户不存在"}
	UserPasswordError = ErrorCode{2102, "账号或密码错误"}
	UserDisabled      = ErrorCode{2103, "账号已停用"}
	LoginLocked       = ErrorCode{2104, "登录失败次数过多，请 15 分钟后再试"}
	EmailExists       = ErrorCode{2105, "邮箱已被注册"}
	UsernameExists    = ErrorCode{2106, "用户名已被占用"}
	TenantNotFound    = ErrorCode{2201, "租户不存在"}
	TenantNotJoined   = ErrorCode{2202, "你不在该租户中"}

	AssetNotFound        = ErrorCode{2301, "资产不存在"}
	AssetStockNotEnough  = ErrorCode{2302, "库存不足"}
	AssetKindInvalid     = ErrorCode{2303, "资产类型不合法"}
	AssetStatusInvalid   = ErrorCode{2304, "资产状态不合法"}
	AssetQuantityInvalid = ErrorCode{2305, "资产数量不合法"}
	AssetConflict        = ErrorCode{2306, "资产已被修改，请刷新后重试"}
	AssetRestockDurable  = ErrorCode{2307, "耐用品不支持库存入库"}
	CategoryNotFound     = ErrorCode{2311, "分类不存在"}
	CategoryHasChildren  = ErrorCode{2312, "存在子分类，无法删除"}
	CategoryInUse        = ErrorCode{2313, "分类下仍有资产，无法删除"}
	CategoryCodeExists   = ErrorCode{2314, "分类编码已存在"}
	LocationNotFound     = ErrorCode{2321, "存放位置不存在"}
	LocationHasChildren  = ErrorCode{2322, "存在子位置，无法删除"}
	LocationInUse        = ErrorCode{2323, "位置下仍有资产，无法删除"}

	SubscriptionNotFound             = ErrorCode{2601, "订阅不存在"}
	SubscriptionCycleInvalid         = ErrorCode{2602, "计费周期不合法"}
	SubscriptionStatusInvalid        = ErrorCode{2603, "订阅状态不合法"}
	SubscriptionConflict             = ErrorCode{2605, "订阅已被修改，请刷新后重试"}
	SubscriptionPaymentNotFound      = ErrorCode{2611, "费用记录不存在"}
	SubscriptionPaymentAmountInvalid = ErrorCode{2612, "费用金额不合法"}
	SubscriptionLifetimeRenew        = ErrorCode{2613, "买断制订阅无需续费"}
	SubscriptionDateInvalid          = ErrorCode{2614, "结束日期不能早于开始日期"}
	SubscriptionFeeInvalid           = ErrorCode{2615, "手续费不能为负数"}

	DictTypeInvalid    = ErrorCode{2701, "字典类型不存在"}
	DictItemNotFound   = ErrorCode{2702, "字典项不存在"}
	DictValueExists    = ErrorCode{2703, "字典值已存在"}
	DictSystemReadonly = ErrorCode{2704, "内置字典项不能删除，可停用"}

	NoteNotFound = ErrorCode{2801, "笔记不存在"}

	ShoppingItemNotFound    = ErrorCode{2821, "购物清单项不存在"}
	ShoppingItemExists      = ErrorCode{2822, "该物品已在购物清单中"}
	ShoppingStatusInvalid   = ErrorCode{2823, "购物清单状态不合法"}
	ShoppingSourceInvalid   = ErrorCode{2824, "购物清单来源不合法"}
	ShoppingAlreadyStocked  = ErrorCode{2825, "该物品已入库"}
	ShoppingNotDone         = ErrorCode{2826, "请先将物品标记为已购"}
	ShoppingAssetMissing    = ErrorCode{2827, "该清单项未关联资产，无法入库"}
	ShoppingStockedRevert   = ErrorCode{2828, "已入库的物品不能恢复为待买"}
	ShoppingQuantityInvalid = ErrorCode{2829, "购买数量必须大于 0"}

	BillNotFound      = ErrorCode{2831, "账单不存在"}
	BillCycleInvalid  = ErrorCode{2832, "账单周期不合法"}
	BillStatusInvalid = ErrorCode{2833, "账单状态不合法"}
	BillFinished      = ErrorCode{2834, "该账单已结束"}
	BillNotActive     = ErrorCode{2835, "该账单不在进行中，无法缴费"}
	BillAmountInvalid = ErrorCode{2836, "账单金额不合法"}

	RelayRechargeNotFound      = ErrorCode{2841, "中转充值记录不存在"}
	RelayRechargeAmountInvalid = ErrorCode{2842, "充值金额必须大于 0"}
	RelayRechargeStatusInvalid = ErrorCode{2843, "充值状态不合法"}
	RelayRechargeCreditInvalid = ErrorCode{2844, "到账额度必须大于 0"}
	RelayRechargeDateInvalid   = ErrorCode{2845, "开始日期不能晚于结束日期"}

	SiteRevenueNotFound      = ErrorCode{2851, "站点收入记录不存在"}
	SiteRevenueAmountInvalid = ErrorCode{2852, "实收金额必须大于 0"}
	SiteRevenueStatusInvalid = ErrorCode{2853, "收款状态不合法"}
	SiteRevenueSourceInvalid = ErrorCode{2854, "收入来源不合法"}
	SiteRevenueQuotaInvalid  = ErrorCode{2855, "发放额度必须大于 0"}
	SiteRevenueDateInvalid   = ErrorCode{2856, "开始日期不能晚于结束日期"}

	SiteCheckinNotFound     = ErrorCode{2861, "签到奖励记录不存在"}
	SiteCheckinQuotaInvalid = ErrorCode{2862, "奖励额度必须大于 0"}
	SiteCheckinCountInvalid = ErrorCode{2863, "签到人次必须大于 0"}
	SiteCheckinDateInvalid  = ErrorCode{2864, "开始日期不能晚于结束日期"}

	SiteCostNotFound      = ErrorCode{2871, "运营成本记录不存在"}
	SiteCostTypeInvalid   = ErrorCode{2872, "成本类型不合法"}
	SiteCostAmountInvalid = ErrorCode{2873, "金额必须大于 0"}
	SiteCostCycleInvalid  = ErrorCode{2874, "计费周期不合法"}
	SiteCostStatusInvalid = ErrorCode{2875, "状态不合法"}
	SiteCostDateInvalid   = ErrorCode{2876, "开始日期不能晚于结束日期"}

	MedicalMemberNotFound    = ErrorCode{2881, "就诊人档案不存在"}
	MedicalMemberInUse       = ErrorCode{2882, "该就诊人仍有就诊或消费记录，无法删除"}
	MedicalVisitNotFound     = ErrorCode{2883, "就诊记录不存在"}
	MedicalVisitTypeInvalid  = ErrorCode{2884, "就诊类型不合法"}
	MedicalReimburseInvalid  = ErrorCode{2885, "报销状态不合法"}
	MedicalVisibilityInvalid = ErrorCode{2886, "可见性设置不合法"}
	MedicalAmountInvalid     = ErrorCode{2887, "金额不能为负数"}
	MedicalExpenseNotFound   = ErrorCode{2888, "医疗消费明细不存在"}
	MedicalFeeTypeInvalid    = ErrorCode{2889, "消费分类不合法"}
	MedicalBodyLogNotFound   = ErrorCode{2890, "身材打卡记录不存在"}

	CalendarNotFound        = ErrorCode{2811, "日程不存在"}
	CalendarTypeInvalid     = ErrorCode{2812, "日程类型不合法"}
	CalendarStatusInvalid   = ErrorCode{2813, "日程状态不合法"}
	CalendarDateInvalid     = ErrorCode{2814, "结束时间不能早于开始时间"}
	CalendarPriorityInvalid = ErrorCode{2815, "优先级不合法"}

	AttachmentNotFound          = ErrorCode{2901, "附件不存在"}
	AttachmentBizTypeInvalid    = ErrorCode{2902, "附件业务类型不支持"}
	AttachmentFileEmpty         = ErrorCode{2903, "请选择要上传的文件"}
	AttachmentFileTooLarge      = ErrorCode{2904, "文件超过大小限制"}
	AttachmentFileTypeInvalid   = ErrorCode{2905, "不支持的文件类型"}
	StorageUploadFailed         = ErrorCode{2906, "文件上传失败，请稍后重试"}
	StorageDeleteFailed         = ErrorCode{2907, "文件删除失败，请稍后重试"}
	StorageNotConfigured        = ErrorCode{2908, "存储服务未配置"}
	StorageProviderUnsupported  = ErrorCode{2909, "不支持的存储类型"}
	StorageBucketMissing        = ErrorCode{2910, "存储 bucket 不存在"}
	StorageURLFailed            = ErrorCode{2911, "生成文件地址失败"}
	StorageMultipartUnsupported = ErrorCode{2912, "当前存储不支持分片合并"}
	UploadSessionNotFound       = ErrorCode{2913, "上传会话不存在或已失效"}
	UploadSessionExpired        = ErrorCode{2914, "上传会话已过期，请重新上传"}
	UploadPartInvalid           = ErrorCode{2915, "分片序号或大小不正确"}
	UploadIncomplete            = ErrorCode{2916, "分片尚未全部上传"}
	UploadHashInvalid           = ErrorCode{2917, "文件校验值格式不正确"}
	UploadTooManyParts          = ErrorCode{2918, "分片数量过多，请增大分片大小"}

	RoleNotFound        = ErrorCode{2401, "角色不存在"}
	RoleCodeExists      = ErrorCode{2402, "角色编码已存在"}
	RoleSystemReadonly  = ErrorCode{2403, "内置角色不允许修改或删除"}
	RoleInUse           = ErrorCode{2404, "角色仍有成员使用，无法删除"}
	MemberExists        = ErrorCode{2405, "该用户已是成员"}
	MemberNotFound      = ErrorCode{2406, "成员不存在"}
	OwnerProtected      = ErrorCode{2407, "租户所有者不能被移除或调整角色"}
	SelfProtected       = ErrorCode{2408, "不能移除自己"}
	PermissionInvalid   = ErrorCode{2409, "权限点不存在、已停用或不允许分配"}
	CodeInvalid         = ErrorCode{2410, "验证码不正确"}
	CodeExpired         = ErrorCode{2411, "验证码已过期，请重新获取"}
	CodeTooManyAttempts = ErrorCode{2412, "验证码错误次数过多，请重新获取"}

	InviteNotFound = ErrorCode{2501, "邀请不存在或已失效"}
	InviteExpired  = ErrorCode{2502, "邀请已过期"}
	InviteUsedUp   = ErrorCode{2503, "邀请已被用完"}

	SystemError               = ErrorCode{5000, "系统繁忙，请稍后重试"}
	DBError                   = ErrorCode{5001, "数据操作失败，请稍后重试"}
	MailSendFailed            = ErrorCode{5002, "验证码发送失败，请稍后重试"}
	MailDisabled              = ErrorCode{5003, "邮件服务未启用"}
	MailAPIKeyMissing         = ErrorCode{5004, "请先配置 Resend API Key"}
	NotifyDisabled            = ErrorCode{5005, "通知提醒未启用"}
	NotifyGotifyNotConfigured = ErrorCode{5006, "请先配置 Gotify 地址和 Token"}
	NotifySendFailed          = ErrorCode{5007, "通知发送失败"}
	NotifyEmailNotConfigured  = ErrorCode{5008, "请先配置通知邮箱"}
	NotifyEventInvalid        = ErrorCode{5009, "通知事件不合法"}
	RelaySyncNotConfigured    = ErrorCode{5010, "请先在系统设置中配置站点 BaseURL 与 Token"}
	RelaySyncURLInvalid       = ErrorCode{5011, "站点 BaseURL 格式不合法，请以 http:// 或 https:// 开头"}
	RelaySyncFailed           = ErrorCode{5012, "站点数据同步失败"}
	NotifyChannelNotConfigured = ErrorCode{5013, "请先完善该通知渠道的必填配置"}
	NotifyChannelInvalid       = ErrorCode{5014, "不支持的通知渠道"}
	InboxNotFound              = ErrorCode{5015, "通知不存在"}
	ReminderNotFound           = ErrorCode{5016, "自定义提醒不存在"}
	RecycleModuleInvalid       = ErrorCode{5017, "不支持的回收站模块"}
	RecycleItemNotFound        = ErrorCode{5018, "记录不存在或已恢复"}
	RecycleConflict            = ErrorCode{5019, "恢复失败：同名或同编码的记录已存在，请先处理冲突"}
)

// BizError 是唯一允许业务代码抛出的错误类型。
type BizError struct {
	Code    int
	Message string
	Data    any
}

func (e *BizError) Error() string { return e.Message }

func New(code ErrorCode) *BizError {
	return &BizError{Code: code.Code, Message: code.Message}
}

func NewMsg(code ErrorCode, message string) *BizError {
	if message == "" {
		message = code.Message
	}
	return &BizError{Code: code.Code, Message: message}
}

func NewData(code ErrorCode, message string, data any) *BizError {
	if message == "" {
		message = code.Message
	}
	return &BizError{Code: code.Code, Message: message, Data: data}
}

func NewCode(code int, message string) *BizError {
	if message == "" {
		message = SystemError.Message
	}
	return &BizError{Code: code, Message: message}
}
