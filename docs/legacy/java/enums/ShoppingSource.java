package com.myfinal.fms.shopping.enums;

import java.util.Arrays;

/**
 * 购物清单来源。数据库存 code。
 */
public enum ShoppingSource {

    MANUAL("手动添加"),
    LOW_STOCK("库存不足"),
    EXPIRING("临期补货");

    private final String label;

    ShoppingSource(String label) {
        this.label = label;
    }

    public String getLabel() {
        return label;
    }

    public static boolean isValid(String code) {
        return Arrays.stream(values()).anyMatch(source -> source.name().equals(code));
    }
}
