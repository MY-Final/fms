package com.myfinal.fms.calendar.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;

public record CalendarStatusDTO(
        @NotBlank(message = "状态不能为空")
        @Pattern(regexp = "OPEN|DONE|CANCELLED", message = "状态非法") String status) {
}
