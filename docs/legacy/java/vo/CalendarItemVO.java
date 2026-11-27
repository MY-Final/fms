package com.myfinal.fms.calendar.vo;

import java.time.LocalDateTime;

public record CalendarItemVO(
        Long id,
        String itemType,
        String title,
        String description,
        LocalDateTime startTime,
        LocalDateTime endTime,
        Boolean allDay,
        String status,
        String priority,
        String color,
        LocalDateTime createTime,
        LocalDateTime updateTime) {
}
