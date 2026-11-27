package com.myfinal.fms.system.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.common.util.RequestUtils;
import com.myfinal.fms.system.dto.LoginDTO;
import com.myfinal.fms.system.dto.PasswordChangeDTO;
import com.myfinal.fms.system.dto.SwitchTenantDTO;
import com.myfinal.fms.system.service.AuthService;
import com.myfinal.fms.system.vo.CurrentUserVO;
import com.myfinal.fms.system.vo.LoginVO;
import com.myfinal.fms.system.vo.TenantVO;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

/**
 * 登录、选租户、当前登录态。除 login 外都需要登录态。
 */
@Tag(name = "认证", description = "登录、切租户、当前用户与退出")
@RestController
@RequestMapping("/api/v1/auth")
@RequiredArgsConstructor
public class AuthController {

    private final AuthService authService;

    @PostMapping("/login")
    public ApiResult<LoginVO> login(@Valid @RequestBody LoginDTO dto, HttpServletRequest request) {
        return ApiResult.ok(authService.login(dto, RequestUtils.clientIp(request), request.getHeader("User-Agent")));
    }

    @GetMapping("/tenants")
    public ApiResult<List<TenantVO>> tenants() {
        return ApiResult.ok(authService.myTenants());
    }

    @PostMapping("/tenant/switch")
    public ApiResult<LoginVO> switchTenant(@Valid @RequestBody SwitchTenantDTO dto, HttpServletRequest request) {
        return ApiResult.ok(authService.switchTenant(dto, RequestUtils.clientIp(request), request.getHeader("User-Agent")));
    }

    @GetMapping("/me")
    public ApiResult<CurrentUserVO> me() {
        return ApiResult.ok(authService.currentUser());
    }

    @PostMapping("/logout")
    public ApiResult<Void> logout() {
        authService.logout();
        return ApiResult.ok();
    }

    @PostMapping("/password/change")
    public ApiResult<Void> changePassword(@Valid @RequestBody PasswordChangeDTO dto) {
        authService.changePassword(dto.oldPassword(), dto.newPassword());
        return ApiResult.ok();
    }
}
