package com.myfinal.fms.system.vo;

import java.time.LocalDateTime;

public record MailConfigVO(
        boolean enabled,
        String provider,
        String fromAddress,
        String replyTo,
        String apiKeyMasked,
        boolean apiKeyConfigured,
        String baseUrl,
        int dailyLimit,
        int perEmailDailyLimit,
        int perIpDailyLimit,
        int cooldownSeconds,
        int codeTtlSeconds,
        int maxAttempts,
        LocalDateTime updateTime) {
}
