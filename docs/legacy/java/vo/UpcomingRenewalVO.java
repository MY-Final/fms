package com.myfinal.fms.subscription.vo;

import java.math.BigDecimal;
import java.time.LocalDate;

public record UpcomingRenewalVO(
        Long id,
        String name,
        String vendor,
        LocalDate endDate,
        long daysLeft,
        BigDecimal price,
        String currency,
        Boolean autoRenew,
        Integer remindDays) {
}
