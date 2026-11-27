package com.myfinal.fms.system.dto;

import jakarta.validation.Valid;
import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

import java.util.List;

public record NotificationConfigUpdateDTO(
        Boolean emailEnabled,
        @Email(message = "通知邮箱格式不正确")
        @Size(max = 255, message = "通知邮箱最多 255 个字符") String notifyEmail,
        @Min(value = 1, message = "提醒天数不能小于 1")
        @Max(value = 30, message = "提醒天数不能大于 30") Integer reminderDays,
        Boolean gotifyEnabled,
        @Pattern(regexp = "^$|https?://.+", message = "Gotify 地址必须以 http:// 或 https:// 开头")
        @Size(max = 255, message = "Gotify 地址最多 255 个字符") String gotifyUrl,
        @Size(max = 255, message = "Gotify Token 最多 255 个字符") String gotifyToken,
        Boolean clearGotifyToken,
        @Min(value = 0, message = "优先级不能小于 0")
        @Max(value = 10, message = "优先级不能大于 10") Integer gotifyPriority,
        @Valid List<NotificationRuleUpdateDTO> rules) {
}
