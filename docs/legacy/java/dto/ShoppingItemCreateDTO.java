package com.myfinal.fms.shopping.dto;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

import java.math.BigDecimal;

public record ShoppingItemCreateDTO(
        @NotBlank(message = "物品名称不能为空")
        @Size(max = 100, message = "物品名称最多 100 个字符") String name,
        Long categoryId,
        @DecimalMin(value = "0.001", message = "数量必须大于 0") BigDecimal quantity,
        @Size(max = 16, message = "单位最多 16 个字符") String unit,
        Long assetId,
        @Size(max = 16, message = "来源不合法") String source,
        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
