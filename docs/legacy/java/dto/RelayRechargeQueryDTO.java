package com.myfinal.fms.relay.dto;

import jakarta.validation.constraints.Size;

import java.time.LocalDate;

public record RelayRechargeQueryDTO(
        @Size(max = 64, message = "关键词最多 64 个字符") String keyword,
        @Size(max = 16, message = "充值状态不合法") String status,
        @Size(max = 100, message = "上游平台最多 100 个字符") String platform,
        LocalDate fromDate,
        LocalDate toDate) {
}
