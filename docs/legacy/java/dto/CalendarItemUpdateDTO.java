package com.myfinal.fms.calendar.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

import java.time.LocalDateTime;

public record CalendarItemUpdateDTO(
        @NotBlank(message = "类型不能为空")
        @Pattern(regexp = "EVENT|TASK", message = "类型只能是 EVENT 或 TASK") String itemType,
        @NotBlank(message = "标题不能为空")
        @Size(max = 120, message = "标题最多 120 个字符") String title,
        @Size(max = 2000, message = "描述最多 2000 个字符") String description,
        @NotNull(message = "开始时间不能为空") LocalDateTime startTime,
        LocalDateTime endTime,
        Boolean allDay,
        @Size(max = 16, message = "状态非法") String status,
        @Size(max = 16, message = "优先级非法") String priority,
        @Pattern(regexp = "^#[0-9A-Fa-f]{6}$", message = "颜色格式应为 #RRGGBB") String color) {
}
