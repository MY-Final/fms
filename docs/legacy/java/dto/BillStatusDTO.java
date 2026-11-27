package com.myfinal.fms.bill.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record BillStatusDTO(
        @NotBlank(message = "状态不能为空")
        @Size(max = 16, message = "状态不合法") String status) {
}
