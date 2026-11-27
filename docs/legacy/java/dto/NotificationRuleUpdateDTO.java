package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

public record NotificationRuleUpdateDTO(
        @NotBlank(message = "事件类型不能为空") String eventType,
        Boolean emailEnabled,
        Boolean gotifyEnabled) {
}
