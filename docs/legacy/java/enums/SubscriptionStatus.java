package com.myfinal.fms.subscription.enums;

/**
 * 订阅的持久化状态。临期/过期由 end_date 计算，不落库。
 */
public enum SubscriptionStatus {
    ACTIVE,
    PAUSED,
    CANCELLED;

    public static boolean isValid(String value) {
        if (value == null) {
            return false;
        }
        for (SubscriptionStatus status : values()) {
            if (status.name().equals(value)) {
                return true;
            }
        }
        return false;
    }
}
