package com.myfinal.fms.system.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.system.dto.RoleCreateDTO;
import com.myfinal.fms.system.dto.RoleUpdateDTO;
import com.myfinal.fms.system.service.TenantRoleService;
import com.myfinal.fms.system.vo.PermissionVO;
import com.myfinal.fms.system.vo.RoleVO;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

/**
 * 租户内角色与权限点。
 *
 * /permissions 返回的是"可分配给租户角色的权限点字典"，平台级权限永远不出现在这里。
 */
@Tag(name = "角色权限", description = "租户角色与权限点管理")
@RestController
@RequestMapping("/api/v1/tenant")
@RequiredArgsConstructor
public class TenantRoleController {

    private final TenantRoleService tenantRoleService;

    @GetMapping("/roles")
    @SaCheckPermission("system:role:query")
    public ApiResult<List<RoleVO>> listRoles() {
        return ApiResult.ok(tenantRoleService.listRoles());
    }

    @PostMapping("/roles")
    @SaCheckPermission("system:role:add")
    public ApiResult<Long> createRole(@Valid @RequestBody RoleCreateDTO dto) {
        return ApiResult.ok(tenantRoleService.createRole(dto));
    }

    @PutMapping("/roles/{roleId}")
    @SaCheckPermission("system:role:edit")
    public ApiResult<Void> updateRole(@PathVariable Long roleId, @Valid @RequestBody RoleUpdateDTO dto) {
        tenantRoleService.updateRole(roleId, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/roles/{roleId}")
    @SaCheckPermission("system:role:delete")
    public ApiResult<Void> deleteRole(@PathVariable Long roleId) {
        tenantRoleService.deleteRole(roleId);
        return ApiResult.ok();
    }

    @GetMapping("/permissions")
    @SaCheckPermission("system:role:query")
    public ApiResult<List<PermissionVO>> listPermissions() {
        return ApiResult.ok(tenantRoleService.listPermissions());
    }
}
