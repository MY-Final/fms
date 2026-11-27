package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotNull;

/**
 * 创建邀请。默认 7 天有效、1 次可用；expireDays 限制在 1-30，maxUses 限制在 1-100。
 */
public record InviteCreateDTO(
        @NotNull(message = "请选择邀请角色") Long roleId,
        @Min(value = 1, message = "有效期至少 1 天") @Max(value = 30, message = "有效期最多 30 天") Integer expireDays,
        @Min(value = 1, message = "使用次数至少 1 次") @Max(value = 100, message = "使用次数最多 100 次") Integer maxUses) {
}
