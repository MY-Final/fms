package com.myfinal.fms.system.vo;

import java.util.List;

/**
 * 当前登录态快照，前端刷新页面后用它还原路由与按钮权限。
 */
public record CurrentUserVO(
        Long userId,
        String username,
        String nickname,
        boolean platformAdmin,
        Long tenantId,
        String tenantName,
        List<String> roles,
        List<String> permissions) {
}
