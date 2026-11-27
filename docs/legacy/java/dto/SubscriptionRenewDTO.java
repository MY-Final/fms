package com.myfinal.fms.subscription.dto;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.Digits;
import jakarta.validation.constraints.Size;

import java.math.BigDecimal;
import java.time.LocalDate;

/**
 * 续费：金额、汇率、渠道留空时沿用订阅配置。
 */
public record SubscriptionRenewDTO(
        @DecimalMin(value = "0", message = "金额不能为负数")
        @Digits(integer = 10, fraction = 2, message = "金额最多 10 位整数、2 位小数") BigDecimal amount,
        @Size(max = 8, message = "币种非法") String currency,
        @DecimalMin(value = "0", inclusive = false, message = "汇率必须大于 0")
        @Digits(integer = 8, fraction = 4, message = "汇率最多 8 位整数、4 位小数") BigDecimal exchangeRate,
        @DecimalMin(value = "0", message = "手续费不能为负数")
        @Digits(integer = 10, fraction = 2, message = "手续费最多 10 位整数、2 位小数") BigDecimal fee,
        LocalDate paidDate,
        @Size(max = 32, message = "支付渠道最多 32 个字符") String paymentChannel,
        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
