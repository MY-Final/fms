package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.NotNull;

/**
 * 切换租户入参。后端会校验"你真的在这个租户里"，不会盲信前端传的ID。
 */
public record SwitchTenantDTO(@NotNull(message = "租户ID不能为空") Long tenantId) {
}
