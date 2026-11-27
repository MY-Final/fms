package com.myfinal.fms.relay.vo;

import java.math.BigDecimal;
import java.time.LocalDateTime;

public record RelayRechargeStatsVO(
        BigDecimal totalAmount,
        BigDecimal monthAmount,
        BigDecimal pendingAmount,
        long pendingCount,
        long totalCount,
        LocalDateTime lastPaidTime) {
}
