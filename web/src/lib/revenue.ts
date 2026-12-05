import type { SiteRevenueVO } from "@/types/relay"

// 赠送/补偿额度：没有实收金额，但确实发放了额度（同步自日志的「补偿」「举报奖」等，
// 或手工登记的纯赠送）。余额支付的套餐订阅同样是实收 0，但额度是订单本身的价值，
// 不是额外赠送，所以排除 subscription。与后端 relay.RevenueQueryDTO.Gift 的条件一致。
export function isQuotaGrant(item: SiteRevenueVO): boolean {
  return (
    Number(item.amount) <= 0 &&
    Number(item.quotaAmount ?? 0) > 0 &&
    item.source !== "subscription"
  )
}
