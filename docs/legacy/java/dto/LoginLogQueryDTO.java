package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.Size;

import java.time.LocalDate;

public record LoginLogQueryDTO(
        @Size(max = 64, message = "关键词最多 64 个字符") String keyword,
        @Min(value = 0, message = "状态非法")
        @Max(value = 1, message = "状态非法") Integer success,
        LocalDate fromDate,
        LocalDate toDate) {
}
