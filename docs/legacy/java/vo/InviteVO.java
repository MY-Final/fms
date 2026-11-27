package com.myfinal.fms.system.vo;

import java.time.LocalDateTime;

/**
 * 邀请管理列表项。
 */
public record InviteVO(
        Long id,
        String inviteCode,
        Long roleId,
        String roleName,
        Integer maxUses,
        Integer usedCount,
        LocalDateTime expireTime,
        Integer status) {
}
