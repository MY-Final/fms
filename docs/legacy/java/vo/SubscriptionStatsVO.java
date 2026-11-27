package com.myfinal.fms.subscription.vo;

import java.math.BigDecimal;
import java.util.List;

public record SubscriptionStatsVO(
        long totalCount,
        long activeCount,
        long pausedCount,
        long cancelledCount,
        long expiringCount,
        long upcomingCount,
        BigDecimal monthlyCostCny,
        BigDecimal yearlyCostCny,
        BigDecimal thisYearPaidCny,
        BigDecimal totalPaidCny,
        long paymentCount,
        List<CategorySpendVO> categorySpend,
        List<UpcomingRenewalVO> upcoming) {
}
