package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.NotEmpty;

import java.util.List;

/**
 * 调整成员角色：全量覆盖，不做增量，避免前端状态与服务端不一致。
 */
public record MemberRolesDTO(@NotEmpty(message = "至少选择一个角色") List<Long> roleIds) {
}
