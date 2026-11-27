package com.myfinal.fms.asset.vo;

import java.math.BigDecimal;
import java.time.LocalDate;
import java.time.LocalDateTime;

/**
 * 资产列表/详情视图。
 */
public record AssetItemVO(
        Long id,
        String assetCode,
        String kind,
        Long categoryId,
        String categoryName,
        Long locationId,
        String locationName,
        String name,
        String brand,
        String model,
        String spec,
        String barcode,
        String sn,
        String unit,
        BigDecimal quantity,
        BigDecimal warnQuantity,
        BigDecimal purchasePrice,
        BigDecimal currentValue,
        String currency,
        String purchaseChannel,
        LocalDate purchaseDate,
        LocalDate warrantyEnd,
        LocalDate expireDate,
        String status,
        String tags,
        String remark,
        LocalDateTime createTime) {
}
