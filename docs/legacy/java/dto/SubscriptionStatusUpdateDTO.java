package com.myfinal.fms.subscription.dto;

import jakarta.validation.constraints.NotBlank;

public record SubscriptionStatusUpdateDTO(
        @NotBlank(message = "状态不能为空") String status) {
}
