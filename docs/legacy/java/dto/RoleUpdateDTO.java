package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotEmpty;

import java.util.List;

/**
 * 修改自定义角色：编码不可改，权限点全量覆盖。
 */
public record RoleUpdateDTO(
        @NotBlank(message = "角色名称不能为空") String roleName,
        String dataScope,
        @NotEmpty(message = "至少选择一个权限点") List<Long> permissionIds) {
}
