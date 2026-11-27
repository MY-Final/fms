package com.myfinal.fms.bill.vo;

import java.math.BigDecimal;
import java.time.LocalDate;
import java.time.LocalDateTime;

public record BillPaymentVO(
        Long id,
        Long billId,
        String billName,
        LocalDate dueDate,
        BigDecimal amount,
        LocalDate paidDate,
        String paymentChannel,
        Long paidBy,
        String paidByName,
        String remark,
        LocalDateTime createTime) {
}
