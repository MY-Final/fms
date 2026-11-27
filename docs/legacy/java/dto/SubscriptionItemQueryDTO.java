package com.myfinal.fms.subscription.dto;

import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

/**
 * 订阅列表筛选与排序。status 支持持久化状态和计算状态（EXPIRING/EXPIRED）。
 */
public record SubscriptionItemQueryDTO(
        @Size(max = 64, message = "关键词最多 64 个字符") String keyword,
        @Size(max = 32, message = "分类非法") String category,
        @Size(max = 16, message = "状态非法") String status,
        @Size(max = 16, message = "计费周期非法") String billingCycle,
        Boolean autoRenew,
        @Size(max = 32, message = "排序字段非法") String sortBy,
        @Pattern(regexp = "(?i)asc|desc", message = "排序方向只能是 asc 或 desc") String sortOrder) {
}
