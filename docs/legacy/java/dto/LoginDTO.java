package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.NotBlank;

/**
 * 账号密码登录入参。这里不接收租户ID：登录只负责证明"你是谁"，选租户是下一步。
 */
public record LoginDTO(
        @NotBlank(message = "账号不能为空") String username,
        @NotBlank(message = "密码不能为空") String password) {
}
