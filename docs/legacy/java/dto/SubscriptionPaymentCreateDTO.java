package com.myfinal.fms.subscription.dto;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.Digits;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;

import java.math.BigDecimal;
import java.time.LocalDate;

/**
 * 新增费用记录。
 */
public record SubscriptionPaymentCreateDTO(
        @NotNull(message = "订阅不能为空") Long subscriptionId,
        @NotNull(message = "金额不能为空")
        @DecimalMin(value = "0", message = "金额不能为负数")
        @Digits(integer = 10, fraction = 2, message = "金额最多 10 位整数、2 位小数") BigDecimal amount,
        @NotBlank(message = "币种不能为空")
        @Size(max = 8, message = "币种非法") String currency,
        @DecimalMin(value = "0", inclusive = false, message = "汇率必须大于 0")
        @Digits(integer = 8, fraction = 4, message = "汇率最多 8 位整数、4 位小数") BigDecimal exchangeRate,
        @DecimalMin(value = "0", message = "手续费不能为负数")
        @Digits(integer = 10, fraction = 2, message = "手续费最多 10 位整数、2 位小数") BigDecimal fee,
        @NotNull(message = "支付日期不能为空") LocalDate paidDate,
        LocalDate periodStart,
        LocalDate periodEnd,
        @Size(max = 32, message = "支付渠道最多 32 个字符") String paymentChannel,
        @Size(max = 64, message = "交易号最多 64 个字符") String transactionNo,
        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
