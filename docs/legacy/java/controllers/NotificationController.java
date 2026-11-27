package com.myfinal.fms.system.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.system.dto.NotificationConfigUpdateDTO;
import com.myfinal.fms.system.service.NotificationConfigService;
import com.myfinal.fms.system.service.NotificationService;
import com.myfinal.fms.system.vo.NotificationConfigVO;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@Tag(name = "通知提醒", description = "Gotify / 邮件到期提醒与事件订阅")
@RestController
@RequestMapping("/api/v1/system/notifications")
@RequiredArgsConstructor
public class NotificationController {

    private final NotificationConfigService notificationConfigService;
    private final NotificationService notificationService;

    @GetMapping
    @SaCheckPermission("system:notify:config")
    public ApiResult<NotificationConfigVO> get() {
        return ApiResult.ok(notificationConfigService.get());
    }

    @PutMapping
    @SaCheckPermission("system:notify:config")
    public ApiResult<Void> update(@Valid @RequestBody NotificationConfigUpdateDTO dto) {
        notificationConfigService.update(dto);
        return ApiResult.ok();
    }

    @PostMapping("/remind")
    @SaCheckPermission("system:notify:config")
    public ApiResult<Void> remindNow() {
        notificationService.notifyDailyReminders(true);
        return ApiResult.ok();
    }

    @PostMapping("/test/gotify")
    @SaCheckPermission("system:notify:config")
    public ApiResult<Void> testGotify() {
        notificationService.testGotify();
        return ApiResult.ok();
    }
}
