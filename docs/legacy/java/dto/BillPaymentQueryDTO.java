package com.myfinal.fms.bill.dto;

import jakarta.validation.constraints.Size;

public record BillPaymentQueryDTO(
        Long billId,
        @Size(max = 64, message = "关键词最多 64 个字符") String keyword) {
}
