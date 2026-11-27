package com.myfinal.fms.bill.enums;

import java.util.Arrays;

/**
 * 账单状态。数据库存 code。
 */
public enum BillStatus {

    ACTIVE("进行中"),
    PAUSED("已暂停"),
    FINISHED("已结束");

    private final String label;

    BillStatus(String label) {
        this.label = label;
    }

    public String getLabel() {
        return label;
    }

    public static boolean isValid(String code) {
        return Arrays.stream(values()).anyMatch(status -> status.name().equals(code));
    }
}
