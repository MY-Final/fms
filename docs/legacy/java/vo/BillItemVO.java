package com.myfinal.fms.bill.vo;

import java.math.BigDecimal;
import java.time.LocalDate;
import java.time.LocalDateTime;

public record BillItemVO(
        Long id,
        String name,
        String category,
        BigDecimal amount,
        String cycle,
        LocalDate nextDueDate,
        Integer remindDays,
        Boolean autoPay,
        String paymentChannel,
        String status,
        String remark,
        LocalDateTime createTime,
        LocalDateTime updateTime) {
}
