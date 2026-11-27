package com.myfinal.fms.system.vo;

import java.time.LocalDateTime;
import java.util.List;

public record NotificationConfigVO(
        boolean emailEnabled,
        String notifyEmail,
        int reminderDays,
        boolean gotifyEnabled,
        String gotifyUrl,
        String gotifyTokenMasked,
        boolean gotifyTokenConfigured,
        int gotifyPriority,
        boolean mailReady,
        List<NotificationRuleVO> rules,
        LocalDateTime updateTime) {
}
