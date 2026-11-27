package com.myfinal.fms.subscription.vo;

import java.math.BigDecimal;

public record CategorySpendVO(
        String category,
        long count,
        BigDecimal monthlyCostCny) {
}
