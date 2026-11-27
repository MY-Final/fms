package com.myfinal.fms.subscription.vo;

import java.math.BigDecimal;
import java.time.LocalDate;
import java.time.LocalDateTime;

/**
 * 订阅列表/详情视图，含折算金额与计算状态。
 */
public record SubscriptionItemVO(
        Long id,
        String name,
        String vendor,
        String category,
        String plan,
        String accountLabel,
        String ownerName,
        String billingCycle,
        BigDecimal price,
        String currency,
        BigDecimal exchangeRate,
        BigDecimal fee,
        BigDecimal monthlyCostCny,
        BigDecimal yearlyCostCny,
        LocalDate startDate,
        LocalDate endDate,
        Long daysLeft,
        Boolean autoRenew,
        String status,
        String effectiveStatus,
        String paymentChannel,
        Integer remindDays,
        Integer seats,
        String website,
        String tags,
        String remark,
        LocalDateTime createTime,
        LocalDateTime updateTime) {
}
