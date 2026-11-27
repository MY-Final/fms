package com.myfinal.fms.asset.dto;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

import java.math.BigDecimal;
import java.time.LocalDate;

/**
 * 新建资产。耐用品 quantity 会被规范为 1；消耗品必须给数量。
 */
public record AssetItemCreateDTO(
        @NotBlank(message = "资产名称不能为空") @Size(max = 100, message = "资产名称最多 100 个字符") String name,

        @NotBlank(message = "资产类型不能为空")
        @Pattern(regexp = "DURABLE|CONSUMABLE", message = "资产类型只能是 DURABLE 或 CONSUMABLE")
        String kind,

        Long categoryId,
        Long locationId,
        @Size(max = 64, message = "品牌最多 64 个字符") String brand,
        @Size(max = 100, message = "型号最多 100 个字符") String model,
        @Size(max = 200, message = "规格最多 200 个字符") String spec,
        @Size(max = 64, message = "条码最多 64 个字符") String barcode,
        @Size(max = 100, message = "序列号最多 100 个字符") String sn,
        @Size(max = 16, message = "单位最多 16 个字符") String unit,

        @DecimalMin(value = "0", message = "数量不能为负数") BigDecimal quantity,
        @DecimalMin(value = "0", message = "预警数量不能为负数") BigDecimal warnQuantity,
        @DecimalMin(value = "0", message = "购入价不能为负数") BigDecimal purchasePrice,
        @DecimalMin(value = "0", message = "当前估值不能为负数") BigDecimal currentValue,

        LocalDate purchaseDate,
        LocalDate warrantyEnd,
        LocalDate expireDate,
        @Size(max = 3, message = "币种最多 3 个字符") String currency,
        @Size(max = 64, message = "购买渠道最多 64 个字符") String purchaseChannel,
        @Size(max = 16, message = "状态不合法") String status,
        @Size(max = 255, message = "标签最多 255 个字符") String tags,
        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
