package com.myfinal.fms.shopping.enums;

import java.util.Arrays;

/**
 * 购物清单状态。数据库存 code。
 */
public enum ShoppingStatus {

    TODO("待买"),
    DONE("已购");

    private final String label;

    ShoppingStatus(String label) {
        this.label = label;
    }

    public String getLabel() {
        return label;
    }

    public static boolean isValid(String code) {
        return Arrays.stream(values()).anyMatch(status -> status.name().equals(code));
    }
}
