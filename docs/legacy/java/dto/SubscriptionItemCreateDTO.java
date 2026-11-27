package com.myfinal.fms.subscription.dto;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.Digits;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;

import java.math.BigDecimal;
import java.time.LocalDate;

/**
 * 新增订阅。
 */
public record SubscriptionItemCreateDTO(
        @NotBlank(message = "订阅名称不能为空")
        @Size(max = 100, message = "订阅名称最多 100 个字符") String name,
        @NotBlank(message = "服务商不能为空")
        @Size(max = 64, message = "服务商最多 64 个字符") String vendor,
        @Size(max = 32, message = "分类非法") String category,
        @Size(max = 64, message = "套餐最多 64 个字符") String plan,
        @Size(max = 128, message = "账号标识最多 128 个字符") String accountLabel,
        @Size(max = 64, message = "使用人最多 64 个字符") String ownerName,
        @Size(max = 16, message = "计费周期非法") String billingCycle,
        @NotNull(message = "价格不能为空")
        @DecimalMin(value = "0", message = "价格不能为负数")
        @Digits(integer = 10, fraction = 2, message = "价格最多 10 位整数、2 位小数") BigDecimal price,
        @Size(max = 8, message = "币种非法") String currency,
        @DecimalMin(value = "0", inclusive = false, message = "汇率必须大于 0")
        @Digits(integer = 8, fraction = 4, message = "汇率最多 8 位整数、4 位小数") BigDecimal exchangeRate,
        @DecimalMin(value = "0", message = "手续费不能为负数")
        @Digits(integer = 10, fraction = 2, message = "手续费最多 10 位整数、2 位小数") BigDecimal fee,
        @NotNull(message = "开始日期不能为空") LocalDate startDate,
        LocalDate endDate,
        Boolean autoRenew,
        @Size(max = 16, message = "订阅状态非法") String status,
        @Size(max = 32, message = "支付渠道最多 32 个字符") String paymentChannel,
        @Min(value = 0, message = "提醒天数不能小于 0")
        @Max(value = 365, message = "提醒天数不能超过 365") Integer remindDays,
        @Min(value = 1, message = "席位数至少为 1")
        @Max(value = 1000, message = "席位数不能超过 1000") Integer seats,
        @Size(max = 255, message = "网址最多 255 个字符") String website,
        @Size(max = 255, message = "标签最多 255 个字符") String tags,
        @Size(max = 500, message = "备注最多 500 个字符") String remark,
        Boolean recordPayment) {
}
