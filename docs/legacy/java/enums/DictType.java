package com.myfinal.fms.system.enums;

import java.util.Arrays;

/**
 * 可在后台维护的字典类型。计费周期、状态这类驱动业务逻辑的枚举不放进字典。
 */
public enum DictType {
    SUBSCRIPTION_VENDOR("subscription_vendor", "服务商", "订阅服务商与工具"),
    SUBSCRIPTION_CATEGORY("subscription_category", "订阅分类", "订阅分类与统计分组"),
    PAYMENT_CHANNEL("payment_channel", "支付/缴费渠道", "订阅费用与账单的支付/缴费渠道"),
    BILL_CATEGORY("bill_category", "账单分类", "水电燃气、物业、房租等账单分类");

    private final String code;
    private final String label;
    private final String description;

    DictType(String code, String label, String description) {
        this.code = code;
        this.label = label;
        this.description = description;
    }

    public String code() {
        return code;
    }

    public String label() {
        return label;
    }

    public String description() {
        return description;
    }

    public static DictType of(String code) {
        return Arrays.stream(values())
                .filter(type -> type.code.equals(code))
                .findFirst()
                .orElse(null);
    }
}
