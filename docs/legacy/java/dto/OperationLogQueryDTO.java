package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.Size;

import java.time.LocalDate;

public record OperationLogQueryDTO(
        @Size(max = 64, message = "关键词最多 64 个字符") String keyword,
        @Size(max = 32, message = "模块最多 32 个字符") String module,
        @Min(value = 0, message = "状态非法")
        @Max(value = 1, message = "状态非法") Integer success,
        LocalDate fromDate,
        LocalDate toDate) {
}
