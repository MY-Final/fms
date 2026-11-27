package com.myfinal.fms.system.vo;

/**
 * 权限点字典项（分配角色权限时使用）。平台级权限不会出现在这里。
 */
public record PermissionVO(Long id, String permCode, String permName, String module, String permType) {
}
