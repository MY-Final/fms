package com.myfinal.fms.bill.dto;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;

import java.math.BigDecimal;
import java.time.LocalDate;

public record BillPayDTO(
        @NotNull(message = "缴费金额不能为空")
        @DecimalMin(value = "0.01", message = "缴费金额必须大于 0") BigDecimal amount,
        LocalDate paidDate,
        @Size(max = 32, message = "缴费方式不合法") String paymentChannel,
        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
