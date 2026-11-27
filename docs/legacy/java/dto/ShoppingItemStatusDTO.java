package com.myfinal.fms.shopping.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record ShoppingItemStatusDTO(
        @NotBlank(message = "状态不能为空")
        @Size(max = 16, message = "状态不合法") String status) {
}
