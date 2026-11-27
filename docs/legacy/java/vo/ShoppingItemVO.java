package com.myfinal.fms.shopping.vo;

import java.math.BigDecimal;
import java.time.LocalDateTime;

public record ShoppingItemVO(
        Long id,
        String name,
        Long categoryId,
        String categoryName,
        BigDecimal quantity,
        String unit,
        String status,
        String source,
        Long assetId,
        Boolean stockedIn,
        LocalDateTime purchasedAt,
        String remark,
        LocalDateTime createTime,
        LocalDateTime updateTime) {
}
