package com.myfinal.fms.asset.vo;

import java.math.BigDecimal;

/**
 * 资产台账顶部指标。
 */
public record AssetStatsVO(
        long totalCount,
        BigDecimal totalValue,
        long expiringCount,
        long lentCount) {
}
