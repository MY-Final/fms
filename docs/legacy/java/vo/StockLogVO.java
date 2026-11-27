package com.myfinal.fms.asset.vo;

import java.math.BigDecimal;
import java.time.LocalDateTime;

/**
 * 资产流水视图。
 */
public record StockLogVO(
        Long id,
        String bizType,
        BigDecimal changeQuantity,
        BigDecimal beforeQuantity,
        BigDecimal afterQuantity,
        String beforeStatus,
        String afterStatus,
        Long operUserId,
        LocalDateTime operTime,
        String remark) {
}
