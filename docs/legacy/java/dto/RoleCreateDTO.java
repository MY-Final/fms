package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotEmpty;
import jakarta.validation.constraints.Pattern;

import java.util.List;

/**
 * 新建自定义角色。roleCode 创建后不可修改，避免历史授权记录对不上。
 */
public record RoleCreateDTO(
        @NotBlank(message = "角色编码不能为空")
        @Pattern(regexp = "^[A-Z][A-Z0-9_]{1,31}$", message = "角色编码只能是大写字母、数字、下划线，且以字母开头")
        String roleCode,
        @NotBlank(message = "角色名称不能为空") String roleName,
        String dataScope,
        @NotEmpty(message = "至少选择一个权限点") List<Long> permissionIds) {
}
