package com.myfinal.fms.relay.vo;

import java.math.BigDecimal;
import java.time.LocalDateTime;

public record RelayRechargeVO(
        Long id,
        String platform,
        String accountLabel,
        BigDecimal amount,
        BigDecimal creditAmount,
        String creditCurrency,
        BigDecimal unitCost,
        LocalDateTime paidTime,
        String paymentChannel,
        String transactionNo,
        String status,
        String remark,
        LocalDateTime createTime,
        LocalDateTime updateTime) {
}
