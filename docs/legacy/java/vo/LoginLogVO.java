package com.myfinal.fms.system.vo;

import java.time.LocalDateTime;

public record LoginLogVO(
        Long id,
        Long userId,
        String username,
        String loginType,
        Integer success,
        String message,
        String ip,
        String ipLocation,
        String userAgent,
        LocalDateTime loginTime) {
}
