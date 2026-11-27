package com.myfinal.fms.asset.enums;

import java.util.Arrays;

/**
 * 资产状态。耐用品与消耗品共用一套 code，展示文案由前端映射。
 */
public enum AssetStatus {

    IN_USE("在用"),
    IDLE("闲置"),
    LENT("借出"),
    REPAIRING("维修中"),
    SOLD("已出售"),
    SCRAPPED("已报废"),
    LOST("已丢失"),
    DEPLETED("已耗尽");

    private final String label;

    AssetStatus(String label) {
        this.label = label;
    }

    public String getLabel() {
        return label;
    }

    public static boolean isValid(String code) {
        return Arrays.stream(values()).anyMatch(status -> status.name().equals(code));
    }
}
