package com.myfinal.fms.system.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.common.api.PageQuery;
import com.myfinal.fms.common.api.PageResult;
import com.myfinal.fms.system.dto.LoginLogQueryDTO;
import com.myfinal.fms.system.dto.OperationLogQueryDTO;
import com.myfinal.fms.system.service.AuditLogService;
import com.myfinal.fms.system.vo.LoginLogVO;
import com.myfinal.fms.system.vo.OperationLogVO;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

@Tag(name = "操作日志", description = "业务操作审计与登录日志")
@RestController
@RequestMapping("/api/v1/system/logs")
@RequiredArgsConstructor
public class AuditLogController {

    private final AuditLogService auditLogService;

    @GetMapping("/operations")
    @SaCheckPermission("system:log:operation:view")
    public ApiResult<PageResult<OperationLogVO>> operations(
            @Valid PageQuery page, @Valid OperationLogQueryDTO query) {
        return ApiResult.ok(auditLogService.pageOperations(page, query));
    }

    @GetMapping("/logins")
    @SaCheckPermission("system:log:login:query")
    public ApiResult<PageResult<LoginLogVO>> logins(
            @Valid PageQuery page, @Valid LoginLogQueryDTO query) {
        return ApiResult.ok(auditLogService.pageLogins(page, query));
    }
}
