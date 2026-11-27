package com.myfinal.fms.subscription.vo;

import java.math.BigDecimal;
import java.time.LocalDate;
import java.time.LocalDateTime;

public record SubscriptionPaymentVO(
        Long id,
        Long subscriptionId,
        String subscriptionName,
        String subscriptionVendor,
        BigDecimal amount,
        String currency,
        BigDecimal exchangeRate,
        BigDecimal fee,
        BigDecimal amountCny,
        LocalDate paidDate,
        LocalDate periodStart,
        LocalDate periodEnd,
        String paymentChannel,
        String transactionNo,
        String remark,
        LocalDateTime createTime) {
}
