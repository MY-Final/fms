package com.myfinal.fms.subscription.enums;

import java.math.BigDecimal;
import java.time.LocalDate;

/**
 * 计费周期。months = 0 表示买断，不产生续费。
 */
public enum BillingCycle {
    MONTHLY(1),
    QUARTERLY(3),
    HALF_YEARLY(6),
    YEARLY(12),
    LIFETIME(0);

    private final int months;

    BillingCycle(int months) {
        this.months = months;
    }

    public int months() {
        return months;
    }

    public boolean renewable() {
        return months > 0;
    }

    /**
     * 从起始日计算本周期结束日（含首尾，如 1 月 1 日月付到 1 月 31 日）。
     */
    public LocalDate endOfPeriod(LocalDate start) {
        if (!renewable() || start == null) {
            return null;
        }
        return start.plusMonths(months).minusDays(1);
    }

    /**
     * 续费时从旧结束日顺延一个周期。
     */
    public LocalDate nextRenewal(LocalDate currentEnd) {
        if (!renewable() || currentEnd == null) {
            return null;
        }
        return currentEnd.plusMonths(months);
    }

    public BigDecimal monthlyEquivalent(BigDecimal price) {
        if (price == null || !renewable()) {
            return BigDecimal.ZERO;
        }
        return price.divide(BigDecimal.valueOf(months), 2, java.math.RoundingMode.HALF_UP);
    }

    public static boolean isValid(String value) {
        if (value == null) {
            return false;
        }
        for (BillingCycle cycle : values()) {
            if (cycle.name().equals(value)) {
                return true;
            }
        }
        return false;
    }
}
