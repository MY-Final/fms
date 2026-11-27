package com.myfinal.fms.subscription.dto;

import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

import java.time.LocalDate;

/**
 * 费用记录筛选。
 */
public record SubscriptionPaymentQueryDTO(
        @Size(max = 64, message = "关键词最多 64 个字符") String keyword,
        Long subscriptionId,
        LocalDate fromDate,
        LocalDate toDate,
        @Size(max = 32, message = "排序字段非法") String sortBy,
        @Pattern(regexp = "(?i)asc|desc", message = "排序方向只能是 asc 或 desc") String sortOrder) {
}
