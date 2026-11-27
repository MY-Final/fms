package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotEmpty;

import java.util.List;

/**
 * 添加成员：按账号名邀请已注册用户，必须至少分配一个角色。
 */
public record MemberAddDTO(
        @NotBlank(message = "账号不能为空") String username,
        String nicknameInTenant,
        @NotEmpty(message = "至少选择一个角色") List<Long> roleIds) {
}
