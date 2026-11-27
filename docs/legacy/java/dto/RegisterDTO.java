package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

/**
 * 开放注册 / 邀请注册。inviteCode 为空表示开放注册（自动创建"我的空间"）。
 */
public record RegisterDTO(
        @NotBlank(message = "邮箱不能为空")
        @Email(message = "邮箱格式不正确")
        @Size(max = 64, message = "邮箱过长")
        String email,

        @NotBlank(message = "验证码不能为空")
        @Pattern(regexp = "^\\d{6}$", message = "验证码是 6 位数字")
        String code,

        @NotBlank(message = "用户名不能为空")
        @Pattern(regexp = "^[A-Za-z][A-Za-z0-9_]{2,31}$",
                message = "用户名 3-32 位，以字母开头，只能包含字母、数字、下划线")
        String username,

        @NotBlank(message = "密码不能为空")
        @Pattern(regexp = "^(?=.*[A-Za-z])(?=.*\\d).{8,32}$",
                message = "密码 8-32 位，至少包含字母和数字")
        String password,

        @Size(max = 32, message = "昵称最多 32 个字符")
        String nickname,

        String inviteCode) {
}
