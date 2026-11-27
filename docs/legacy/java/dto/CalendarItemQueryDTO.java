package com.myfinal.fms.calendar.dto;

import jakarta.validation.constraints.Size;

import java.time.LocalDate;

public record CalendarItemQueryDTO(
        LocalDate startDate,
        LocalDate endDate,
        @Size(max = 16, message = "类型非法") String itemType,
        @Size(max = 16, message = "状态非法") String status,
        @Size(max = 120, message = "关键词最多 120 个字符") String keyword) {
}
