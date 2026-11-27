package com.myfinal.fms.system.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.system.dto.MemberAddDTO;
import com.myfinal.fms.system.dto.MemberRolesDTO;
import com.myfinal.fms.system.service.TenantMemberService;
import com.myfinal.fms.system.vo.MemberVO;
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
 * 租户内成员管理。租户管理员（拥有 system:member:*）即可操作，不需要平台超管身份。
 */
@Tag(name = "成员管理", description = "成员列表、添加、角色调整与移除")
@RestController
@RequestMapping("/api/v1/tenant/members")
@RequiredArgsConstructor
public class TenantMemberController {

    private final TenantMemberService tenantMemberService;

    @GetMapping
    @SaCheckPermission("system:member:query")
    public ApiResult<List<MemberVO>> list() {
        return ApiResult.ok(tenantMemberService.listMembers());
    }

    @PostMapping
    @SaCheckPermission("system:member:add")
    public ApiResult<Void> add(@Valid @RequestBody MemberAddDTO dto) {
        tenantMemberService.addMember(dto);
        return ApiResult.ok();
    }

    @PutMapping("/{userId}/roles")
    @SaCheckPermission("system:member:edit")
    public ApiResult<Void> updateRoles(@PathVariable Long userId, @Valid @RequestBody MemberRolesDTO dto) {
        tenantMemberService.updateMemberRoles(userId, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/{userId}")
    @SaCheckPermission("system:member:delete")
    public ApiResult<Void> remove(@PathVariable Long userId) {
        tenantMemberService.removeMember(userId);
        return ApiResult.ok();
    }
}
