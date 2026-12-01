import {
  Bell,
  Box,
  CalendarDays,
  CheckSquare,
  CircleDollarSign,
  Coins,
  CreditCard,
  Database,
  FileClock,
  Gift,
  HeartPulse,
  LayoutDashboard,
  LineChart,
  ListChecks,
  Megaphone,
  NotebookPen,
  Scale,
  Server,
  Settings,
  ShieldUser,
  ShoppingCart,
  Stethoscope,
  Tags,
  Trash2,
  Users,
  Wallet,
  type LucideIcon,
} from "lucide-react"

export type NavItem = {
  label: string
  to: string
  icon: LucideIcon
  permission?: string
}

export type NavGroup = {
  label: string
  items: NavItem[]
}

export const navGroups: NavGroup[] = [
  {
    label: "概览",
    items: [{ label: "概览看板", to: "/overview", icon: LayoutDashboard }],
  },
  {
    label: "业务管理",
    items: [
      { label: "资产台账", to: "/assets", icon: Box, permission: "asset:item:query" },
      {
        label: "会员订阅",
        to: "/subscriptions",
        icon: CreditCard,
        permission: "subscription:item:query",
      },
    ],
  },
  {
    label: "协作",
    items: [
      { label: "记事本", to: "/notes", icon: NotebookPen, permission: "note:item:query" },
      { label: "日程", to: "/calendar", icon: CalendarDays, permission: "calendar:item:query" },
      { label: "任务", to: "/tasks", icon: CheckSquare, permission: "calendar:item:query" },
    ],
  },
  {
    label: "日常",
    items: [
      { label: "购物清单", to: "/shopping", icon: ShoppingCart, permission: "shopping:item:query" },
      { label: "周期账单", to: "/bills", icon: Wallet, permission: "bill:item:query" },
      { label: "通知与提醒", to: "/notifications", icon: Bell, permission: "system:inbox:query" },
    ],
  },
  {
    label: "健康",
    items: [
      { label: "就诊与消费", to: "/medical/visits", icon: Stethoscope, permission: "medical:visit:query" },
      { label: "身材管理", to: "/medical/body", icon: Scale, permission: "medical:body:query" },
      { label: "健康档案", to: "/medical/members", icon: HeartPulse, permission: "medical:member:query" },
    ],
  },
  {
    label: "经营",
    items: [
      { label: "经营看板", to: "/relay/dashboard", icon: LineChart, permission: "relay:revenue:query" },
      { label: "中转充值", to: "/relay/recharges", icon: Coins, permission: "relay:recharge:query" },
      { label: "站点收入", to: "/relay/revenues", icon: CircleDollarSign, permission: "relay:revenue:query" },
      { label: "客户台账", to: "/relay/customers", icon: Users, permission: "relay:revenue:query" },
      { label: "活动效果", to: "/relay/campaigns", icon: Megaphone, permission: "relay:revenue:query" },
      { label: "签到奖励", to: "/relay/checkins", icon: Gift, permission: "relay:checkin:query" },
      { label: "运营成本", to: "/relay/costs", icon: Server, permission: "relay:cost:query" },
    ],
  },
  {
    label: "系统",
    items: [
      { label: "成员与角色", to: "/members", icon: ShieldUser, permission: "system:member:query" },
      { label: "字典管理", to: "/dictionaries", icon: Tags, permission: "system:dict:query" },
      { label: "操作日志", to: "/logs", icon: FileClock, permission: "system:log:operation:view" },
      { label: "回收站", to: "/recycle", icon: Trash2, permission: "system:recycle:query" },
      { label: "系统设置", to: "/settings", icon: Settings },
    ],
  },
]

export const assetKindLabels: Record<string, string> = {
  DURABLE: "耐用品",
  CONSUMABLE: "消耗品",
}

export const assetStatusLabels: Record<string, string> = {
  IN_USE: "在用",
  IDLE: "闲置",
  LENT: "借出",
  REPAIRING: "维修中",
  SOLD: "已出售",
  SCRAPPED: "已报废",
  LOST: "已丢失",
  DEPLETED: "已耗尽",
}

export const assetStatusOptions = Object.entries(assetStatusLabels).map(([value, label]) => ({
  value,
  label,
}))

export const stockBizLabels: Record<string, string> = {
  IN: "入库",
  OUT: "领用",
  ADJUST: "数量调整",
  STATUS: "状态变更",
  BORROW: "借出",
  RETURN: "归还",
  REPAIR: "送修",
  REPAIR_BACK: "修回",
  SOLD: "出售",
  SCRAP: "报废",
  LOST: "丢失",
}

export const billingCycleLabels: Record<string, string> = {
  MONTHLY: "月付",
  QUARTERLY: "季付",
  HALF_YEARLY: "半年付",
  YEARLY: "年付",
  LIFETIME: "买断",
}

export const subscriptionStatusLabels: Record<string, string> = {
  ACTIVE: "生效中",
  PAUSED: "已暂停",
  CANCELLED: "已取消",
  EXPIRING: "即将到期",
  EXPIRED: "已到期",
}

export const billCycleLabels: Record<string, string> = {
  MONTHLY: "月付",
  QUARTERLY: "季付",
  YEARLY: "年付",
  ONCE: "一次性",
}

export const billStatusLabels: Record<string, string> = {
  ACTIVE: "进行中",
  PAUSED: "已暂停",
  FINISHED: "已结束",
}

export const shoppingStatusLabels: Record<string, string> = {
  TODO: "待买",
  DONE: "已购",
}

export const shoppingSourceLabels: Record<string, string> = {
  MANUAL: "手动添加",
  LOW_STOCK: "库存不足",
  EXPIRING: "临期补货",
}

export const relayStatusLabels: Record<string, string> = {
  PAID: "已到账",
  PENDING: "待到账",
  REFUNDED: "已退款",
}

export const revenueStatusLabels: Record<string, string> = {
  PAID: "已收款",
  PENDING: "待支付",
  REFUNDED: "已退款",
}

export const revenueSourceLabels: Record<string, string> = {
  topup: "余额充值",
  subscription: "套餐订阅",
  redemption: "兑换码",
  manual: "手动入账",
}

export const revenuePaymentLabels: Record<string, string> = {
  epay: "易支付",
  alipay: "支付宝",
  wechat: "微信支付",
  qq: "QQ 钱包",
  stripe: "Stripe",
  creem: "Creem",
  waffo: "Waffo",
  redemption_code: "兑换码",
  manual: "手动入账",
}

export const costTypeLabels: Record<string, string> = {
  server: "服务器",
  domain: "域名",
  ssl: "证书 / 安全",
  storage: "存储 / CDN",
  other: "其他",
}

export const costCycleLabels: Record<string, string> = {
  MONTHLY: "月付",
  QUARTERLY: "季付",
  YEARLY: "年付",
  ONCE: "一次性",
}

export const costStatusLabels: Record<string, string> = {
  ACTIVE: "生效中",
  EXPIRED: "已到期",
  CANCELLED: "已停用",
}

export const calendarTypeLabels: Record<string, string> = {
  EVENT: "日程",
  TASK: "任务",
}

export const calendarStatusLabels: Record<string, string> = {
  OPEN: "待办",
  DONE: "已完成",
  CANCELLED: "已取消",
}

export const calendarPriorityLabels: Record<string, string> = {
  LOW: "低",
  NORMAL: "普通",
  HIGH: "高",
}

/** 日程联动模块：中文名 + 主题色，日历格子与当日列表共用 */
export const timelineModuleLabels: Record<string, string> = {
  MEDICAL: "医疗健康",
  SUBSCRIPTION: "会员订阅",
  BILL: "周期账单",
  RELAY: "中转充值",
  SITE: "站点经营",
  ASSET: "资产",
  SHOPPING: "购物清单",
}

export const timelineModuleColors: Record<string, string> = {
  MEDICAL: "#ec4899",
  SUBSCRIPTION: "#8b5cf6",
  BILL: "#f97316",
  RELAY: "#0ea5e9",
  SITE: "#14b8a6",
  ASSET: "#eab308",
  SHOPPING: "#64748b",
}

/** 事件类型中文名，用于当日详情列表 */
export const timelineKindLabels: Record<string, string> = {
  MEDICAL_VISIT: "就诊",
  MEDICAL_FOLLOW_UP: "复诊",
  MEDICAL_BODY: "体重记录",
  MEDICAL_BODY_GOAL: "身材目标",
  MEDICAL_BIRTHDAY: "生日",
  SUBSCRIPTION_EXPIRE: "会员到期",
  SUBSCRIPTION_PAYMENT: "续费缴费",
  BILL_DUE: "账单应还",
  BILL_PAYMENT: "已还款",
  RELAY_RECHARGE: "中转充值",
  RELAY_SETTLE: "充值结算",
  SITE_REVENUE: "收入到账",
  SITE_CHECKIN: "签到奖励",
  SITE_COST_PAYMENT: "成本缴费",
  SITE_COST_EXPIRE: "成本到期",
  ASSET_PURCHASE: "资产购入",
  ASSET_WARRANTY: "保修到期",
  ASSET_EXPIRE: "权益到期",
  SHOPPING_PURCHASED: "已购买",
  SHOPPING_STOCKED: "已入库",
}

/** 待办类事件：需要提前关注的到期/应还 */
export const timelineUpcomingKinds = new Set([
  "MEDICAL_FOLLOW_UP",
  "MEDICAL_BODY_GOAL",
  "SUBSCRIPTION_EXPIRE",
  "BILL_DUE",
  "SITE_COST_EXPIRE",
  "ASSET_WARRANTY",
  "ASSET_EXPIRE",
])

export const dictTypeLabels: Record<string, string> = {
  subscription_vendor: "服务商",
  subscription_category: "订阅分类",
  payment_channel: "支付/缴费渠道",
  bill_category: "账单分类",
}

export const medicalRelationLabels: Record<string, string> = {
  SELF: "本人",
  SPOUSE: "配偶",
  PARENT: "父母",
  CHILD: "子女",
  OTHER: "其他",
}

export const medicalBloodTypeLabels: Record<string, string> = {
  A: "A型",
  B: "B型",
  AB: "AB型",
  O: "O型",
  UNKNOWN: "未知",
}

export const medicalVisitTypeLabels: Record<string, string> = {
  OUTPATIENT: "门诊",
  EMERGENCY: "急诊",
  INPATIENT: "住院",
  CHECKUP: "体检",
  ONLINE: "互联网医院",
}

export const medicalReimburseLabels: Record<string, string> = {
  NONE: "无需报销",
  PENDING: "待理赔",
  REIMBURSED: "已报销",
  REJECTED: "被拒赔",
}

export const medicalFeeTypeLabels: Record<string, string> = {
  REGISTRATION: "挂号费",
  EXAM: "检查检验",
  MEDICINE: "药费",
  TREATMENT: "治疗/手术",
  HOSPITALIZATION: "住院费",
  CHECKUP: "体检费",
  OTHER: "其他",
}

export const logModuleLabels: Record<string, string> = {
  资产台账: "资产台账",
  资产分类: "资产分类",
  存放位置: "存放位置",
  附件: "附件",
  附件分片上传: "附件分片上传",
  周期账单: "周期账单",
  账单缴费记录: "账单缴费记录",
  日程任务: "日程任务",
  记事本: "记事本",
  健康档案: "健康档案",
  就诊记录: "就诊记录",
  医疗消费: "医疗消费",
  身材管理: "身材管理",
  中转充值: "中转充值",
  站点收入: "站点收入",
  签到奖励: "签到奖励",
  运营成本: "运营成本",
  购物清单: "购物清单",
  会员订阅: "会员订阅",
  订阅费用: "订阅费用",
  操作日志: "操作日志",
  字典管理: "字典管理",
  邮件配置: "邮件配置",
  通知提醒: "通知提醒",
  成员管理: "成员管理",
  成员邀请: "成员邀请",
  角色权限: "角色权限",
  其他: "其他",
}

export const eventLabels: Record<string, string> = {
  USER_REGISTERED: "新用户注册",
  PASSWORD_RESET: "找回密码",
  ASSET_EXPIRING: "资产到期",
  SUBSCRIPTION_EXPIRING: "订阅到期",
  BILL_DUE: "账单缴费",
}

export const numeric = (value: number | string | null | undefined) =>
  value == null ? 0 : typeof value === "number" ? value : Number(value) || 0

export const permissionCodes = {
  assetQuery: "asset:item:query",
  assetAdd: "asset:item:add",
  assetEdit: "asset:item:edit",
  assetDelete: "asset:item:delete",
  assetLog: "asset:log:query",
  attachmentQuery: "asset:attachment:query",
  attachmentUpload: "asset:attachment:upload",
  attachmentDelete: "asset:attachment:delete",
  categoryQuery: "asset:category:query",
  categoryAdd: "asset:category:add",
  categoryEdit: "asset:category:edit",
  categoryDelete: "asset:category:delete",
  locationQuery: "asset:location:query",
  locationAdd: "asset:location:add",
  locationEdit: "asset:location:edit",
  locationDelete: "asset:location:delete",
  subscriptionQuery: "subscription:item:query",
  subscriptionAdd: "subscription:item:add",
  subscriptionEdit: "subscription:item:edit",
  subscriptionDelete: "subscription:item:delete",
  paymentQuery: "subscription:payment:query",
  paymentAdd: "subscription:payment:add",
  paymentEdit: "subscription:payment:edit",
  paymentDelete: "subscription:payment:delete",
  noteQuery: "note:item:query",
  noteAdd: "note:item:add",
  noteEdit: "note:item:edit",
  noteDelete: "note:item:delete",
  calendarQuery: "calendar:item:query",
  calendarAdd: "calendar:item:add",
  calendarEdit: "calendar:item:edit",
  calendarDelete: "calendar:item:delete",
  shoppingQuery: "shopping:item:query",
  shoppingAdd: "shopping:item:add",
  shoppingEdit: "shopping:item:edit",
  shoppingDelete: "shopping:item:delete",
  billQuery: "bill:item:query",
  billAdd: "bill:item:add",
  billEdit: "bill:item:edit",
  billDelete: "bill:item:delete",
  billPay: "bill:payment:add",
  relayQuery: "relay:recharge:query",
  relayAdd: "relay:recharge:add",
  relayEdit: "relay:recharge:edit",
  relayDelete: "relay:recharge:delete",
  revenueQuery: "relay:revenue:query",
  revenueAdd: "relay:revenue:add",
  revenueEdit: "relay:revenue:edit",
  revenueDelete: "relay:revenue:delete",
  checkinQuery: "relay:checkin:query",
  checkinAdd: "relay:checkin:add",
  checkinEdit: "relay:checkin:edit",
  checkinDelete: "relay:checkin:delete",
  costQuery: "relay:cost:query",
  costAdd: "relay:cost:add",
  costEdit: "relay:cost:edit",
  costDelete: "relay:cost:delete",
  dictQuery: "system:dict:query",
  dictAdd: "system:dict:add",
  dictEdit: "system:dict:edit",
  dictDelete: "system:dict:delete",
  memberQuery: "system:member:query",
  memberAdd: "system:member:add",
  memberEdit: "system:member:edit",
  memberDelete: "system:member:delete",
  roleQuery: "system:role:query",
  roleAdd: "system:role:add",
  roleEdit: "system:role:edit",
  roleDelete: "system:role:delete",
  logOperation: "system:log:operation:view",
  logLogin: "system:log:login:query",
  mailConfig: "system:mail:config",
  notifyConfig: "system:notify:config",
  inboxQuery: "system:inbox:query",
  inboxEdit: "system:inbox:edit",
  reminderQuery: "system:reminder:query",
  reminderAdd: "system:reminder:add",
  reminderEdit: "system:reminder:edit",
  reminderDelete: "system:reminder:delete",
  reminderTenant: "system:reminder:tenant",
  recycleQuery: "system:recycle:query",
  recycleRestore: "system:recycle:restore",
  recycleDelete: "system:recycle:delete",
  backupExport: "system:backup:export",
  syncConfig: "system:sync:config",
  relaySync: "relay:sync:run",
} as const
