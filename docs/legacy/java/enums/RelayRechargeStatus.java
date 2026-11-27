package com.myfinal.fms.relay.enums;

import java.util.Arrays;

/**
 * 中转充值状态。
 */
public enum RelayRechargeStatus {

    PAID("已到账"),
    PENDING("待到账"),
    REFUNDED("已退款");

    private final String label;

    RelayRechargeStatus(String label) {
        this.label = label;
    }

    public String getLabel() {
        return label;
    }

    public static boolean isValid(String code) {
        return Arrays.stream(values()).anyMatch(status -> status.name().equals(code));
    }
}
