package com.myfinal.fms.system.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.common.mail.MailPort;
import com.myfinal.fms.system.dto.MailConfigUpdateDTO;
import com.myfinal.fms.system.dto.MailTestDTO;
import com.myfinal.fms.system.service.MailConfigService;
import com.myfinal.fms.system.vo.MailConfigVO;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@Tag(name = "邮件配置", description = "Resend 邮件服务后台配置与测试")
@RestController
@RequestMapping("/api/v1/system/mail")
@RequiredArgsConstructor
public class MailConfigController {

    private final MailConfigService mailConfigService;
    private final MailPort mailPort;

    @GetMapping
    @SaCheckPermission("system:mail:config")
    public ApiResult<MailConfigVO> get() {
        return ApiResult.ok(mailConfigService.get());
    }

    @PutMapping
    @SaCheckPermission("system:mail:config")
    public ApiResult<Void> update(@Valid @RequestBody MailConfigUpdateDTO dto) {
        mailConfigService.update(dto);
        return ApiResult.ok();
    }

    @PostMapping("/test")
    @SaCheckPermission("system:mail:config")
    public ApiResult<Void> test(@Valid @RequestBody MailTestDTO dto) {
        mailPort.sendTest(dto.email());
        return ApiResult.ok();
    }
}
