package com.myfinal.fms.system.vo;

public record NotificationRuleVO(
        String eventType,
        String label,
        String description,
        boolean emailEnabled,
        boolean gotifyEnabled) {
}
