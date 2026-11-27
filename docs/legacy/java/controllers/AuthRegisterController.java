package com.myfinal.fms.system.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.common.util.RequestUtils;
import com.myfinal.fms.system.dto.EmailCodeDTO;
import com.myfinal.fms.system.dto.RegisterDTO;
import com.myfinal.fms.system.dto.ResetPasswordDTO;
import com.myfinal.fms.system.service.RegisterService;
import com.myfinal.fms.system.service.TenantInviteService;
import com.myfinal.fms.system.vo.InvitePreviewVO;
import com.myfinal.fms.system.vo.LoginVO;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

/**
 * 注册、找回密码、邀请预览与接受。
 *
 * 除"接受邀请"外都在免登录白名单里；接受邀请需要已登录账号。
 */
@Tag(name = "注册与找回密码", description = "邮箱验证码注册、重置密码与邀请预览")
@RestController
@RequestMapping("/api/v1/auth")
@RequiredArgsConstructor
public class AuthRegisterController {

    private final RegisterService registerService;
    private final TenantInviteService tenantInviteService;

    @PostMapping("/register/code")
    public ApiResult<Void> sendRegisterCode(@Valid @RequestBody EmailCodeDTO dto, HttpServletRequest request) {
        registerService.sendRegisterCode(dto, RequestUtils.clientIp(request));
        return ApiResult.ok();
    }

    @PostMapping("/register")
    public ApiResult<LoginVO> register(@Valid @RequestBody RegisterDTO dto, HttpServletRequest request) {
        return ApiResult.ok(registerService.register(dto, RequestUtils.clientIp(request),
                request.getHeader("User-Agent")));
    }

    @PostMapping("/password/code")
    public ApiResult<Void> sendResetPasswordCode(@Valid @RequestBody EmailCodeDTO dto, HttpServletRequest request) {
        registerService.sendResetPasswordCode(dto, RequestUtils.clientIp(request));
        return ApiResult.ok();
    }

    @PostMapping("/password/reset")
    public ApiResult<Void> resetPassword(@Valid @RequestBody ResetPasswordDTO dto) {
        registerService.resetPassword(dto);
        return ApiResult.ok();
    }

    @GetMapping("/invites/{code}")
    public ApiResult<InvitePreviewVO> previewInvite(@PathVariable String code) {
        return ApiResult.ok(tenantInviteService.preview(code));
    }

    @PostMapping("/invites/{code}/accept")
    public ApiResult<Void> acceptInvite(@PathVariable String code) {
        tenantInviteService.accept(code);
        return ApiResult.ok();
    }
}
