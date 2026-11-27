package com.myfinal.fms.bill.dto;

import jakarta.validation.constraints.Size;

public record BillItemQueryDTO(
        @Size(max = 16, message = "状态不合法") String status,
        @Size(max = 64, message = "关键词最多 64 个字符") String keyword) {
}
