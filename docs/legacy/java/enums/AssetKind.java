package com.myfinal.fms.asset.enums;

import java.util.Arrays;

/**
 * 资产类型。数据库存 code，禁止用数字。
 */
public enum AssetKind {

    DURABLE("耐用品"),
    CONSUMABLE("消耗品");

    private final String label;

    AssetKind(String label) {
        this.label = label;
    }

    public String getLabel() {
        return label;
    }

    public static boolean isValid(String code) {
        return Arrays.stream(values()).anyMatch(kind -> kind.name().equals(code));
    }
}
