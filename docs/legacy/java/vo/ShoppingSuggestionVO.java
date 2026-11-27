package com.myfinal.fms.shopping.vo;

import java.math.BigDecimal;
import java.time.LocalDate;

/**
 * 补货建议：来自消耗品的低库存或临期资产。
 */
public record ShoppingSuggestionVO(
        Long assetId,
        String name,
        Long categoryId,
        String categoryName,
        BigDecimal quantity,
        BigDecimal warnQuantity,
        String unit,
        LocalDate expireDate,
        boolean lowStock,
        boolean expiring) {
}
