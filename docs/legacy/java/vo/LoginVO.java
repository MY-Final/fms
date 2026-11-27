package com.myfinal.fms.system.vo;

import java.util.List;

/**
 * 登录/切换租户的返回。
 *
 * needSelectTenant=true 时 token 还没有绑定租户，只能调 /auth/tenants、/auth/tenant/switch、/auth/logout。
 */
public record LoginVO(
        String token,
        Long userId,
        String nickname,
        Long tenantId,
        String tenantName,
        List<String> roles,
        List<String> permissions,
        boolean needSelectTenant,
        List<TenantVO> tenants) {
}
