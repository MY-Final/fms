package com.myfinal.fms.system.vo;

import java.util.List;

/**
 * 角色详情：含成员数与权限点，前端直接用于编辑回显。
 */
public record RoleVO(
        Long id,
        String roleCode,
        String roleName,
        String dataScope,
        boolean system,
        Integer status,
        long memberCount,
        List<Long> permissionIds,
        List<String> permissionCodes) {
}
