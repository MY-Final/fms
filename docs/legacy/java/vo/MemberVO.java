package com.myfinal.fms.system.vo;

import java.time.LocalDateTime;
import java.util.List;

/**
 * 成员列表项：账号信息 + 租户内昵称 + 角色。
 */
public record MemberVO(
        Long userId,
        String username,
        String nickname,
        String nicknameInTenant,
        String avatar,
        Integer status,
        LocalDateTime joinTime,
        List<RoleBriefVO> roles) {
}
