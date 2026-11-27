package com.myfinal.fms.shopping.dto;

import jakarta.validation.constraints.DecimalMin;
import jakarta.validation.constraints.NotNull;

import java.math.BigDecimal;

public record ShoppingStockInDTO(
        @NotNull(message = "入库数量不能为空")
        @DecimalMin(value = "0.001", message = "入库数量必须大于 0") BigDecimal quantity,
        @DecimalMin(value = "0", message = "单价不能为负数") BigDecimal unitPrice) {
}
