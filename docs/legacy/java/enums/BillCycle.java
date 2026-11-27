package com.myfinal.fms.bill.enums;

import java.time.LocalDate;
import java.util.Arrays;

/**
 * 账单周期。ONCE 不产生下一次到期日。
 */
public enum BillCycle {

    MONTHLY("月付", 1),
    QUARTERLY("季付", 3),
    YEARLY("年付", 12),
    ONCE("一次性", 0);

    private final String label;
    private final int months;

    BillCycle(String label, int months) {
        this.label = label;
        this.months = months;
    }

    public String getLabel() {
        return label;
    }

    public int months() {
        return months;
    }

    public boolean renewable() {
        return months > 0;
    }

    /**
     * 从本次到期日顺延一个周期。
     */
    public LocalDate next(LocalDate currentDue) {
        if (!renewable() || currentDue == null) {
            return currentDue;
        }
        return currentDue.plusMonths(months);
    }

    public static boolean isValid(String code) {
        return Arrays.stream(values()).anyMatch(cycle -> cycle.name().equals(code));
    }

    public static BillCycle of(String code) {
        return Arrays.stream(values())
                .filter(cycle -> cycle.name().equals(code))
                .findFirst()
                .orElse(null);
    }
}
