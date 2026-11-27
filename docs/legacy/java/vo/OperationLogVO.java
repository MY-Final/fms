package com.myfinal.fms.system.vo;

import java.time.LocalDateTime;

public record OperationLogVO(
        Long id,
        Long userId,
        String username,
        String module,
        String action,
        String method,
        String path,
        String ip,
        String userAgent,
        String requestSummary,
        Integer success,
        String errorMessage,
        Integer durationMs,
        LocalDateTime operTime) {
}
