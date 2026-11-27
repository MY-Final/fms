package com.myfinal.fms.system.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.system.dto.InviteCreateDTO;
import com.myfinal.fms.system.service.TenantInviteService;
import com.myfinal.fms.system.vo.InviteVO;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

/**
 * 邀请管理：创建、查看、撤销。权限复用成员管理的权限码。
 */
@Tag(name = "成员邀请", description = "租户成员邀请的创建、查询与撤销")
@RestController
@RequestMapping("/api/v1/tenant/invites")
@RequiredArgsConstructor
public class TenantInviteController {

    private final TenantInviteService tenantInviteService;

    @PostMapping
    @SaCheckPermission("system:member:add")
    public ApiResult<String> create(@Valid @RequestBody InviteCreateDTO dto) {
        return ApiResult.ok(tenantInviteService.create(dto));
    }

    @GetMapping
    @SaCheckPermission("system:member:query")
    public ApiResult<List<InviteVO>> list() {
        return ApiResult.ok(tenantInviteService.list());
    }

    @DeleteMapping("/{inviteId}")
    @SaCheckPermission("system:member:delete")
    public ApiResult<Void> revoke(@PathVariable Long inviteId) {
        tenantInviteService.revoke(inviteId);
        return ApiResult.ok();
    }
}
