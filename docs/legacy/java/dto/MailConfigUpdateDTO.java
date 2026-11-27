package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

/**
 * 邮件配置更新。apiKey 留空表示保留原值；clearApiKey=true 时清空。
 */
public record MailConfigUpdateDTO(
        Boolean enabled,

        @NotBlank(message = "发件人不能为空")
        @Size(max = 255, message = "发件人最多 255 个字符")
        @Pattern(regexp = ".*@.*\\..*", message = "发件人需要包含有效邮箱地址") String fromAddress,

        @Size(max = 255, message = "回复地址最多 255 个字符") String replyTo,

        @Size(max = 512, message = "API Key 最多 512 个字符") String apiKey,

        Boolean clearApiKey,

        @NotBlank(message = "API 地址不能为空")
        @Pattern(regexp = "https?://.+", message = "API 地址必须以 http:// 或 https:// 开头")
        @Size(max = 255, message = "API 地址最多 255 个字符") String baseUrl,

        @Min(value = 1, message = "每日上限不能小于 1")
        @Max(value = 5000, message = "每日上限不能大于 5000") Integer dailyLimit,

        @Min(value = 1, message = "单邮箱上限不能小于 1")
        @Max(value = 1000, message = "单邮箱上限不能大于 1000") Integer perEmailDailyLimit,

        @Min(value = 1, message = "单 IP 上限不能小于 1")
        @Max(value = 10000, message = "单 IP 上限不能大于 10000") Integer perIpDailyLimit,

        @Min(value = 10, message = "冷却时间不能小于 10 秒")
        @Max(value = 3600, message = "冷却时间不能大于 3600 秒") Integer cooldownSeconds,

        @Min(value = 60, message = "验证码有效期不能小于 60 秒")
        @Max(value = 3600, message = "验证码有效期不能大于 3600 秒") Integer codeTtlSeconds,

        @Min(value = 1, message = "最大尝试次数不能小于 1")
        @Max(value = 20, message = "最大尝试次数不能大于 20") Integer maxAttempts) {
}
