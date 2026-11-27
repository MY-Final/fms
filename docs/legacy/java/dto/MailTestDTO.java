package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.Email;
import jakarta.validation.constraints.NotBlank;

public record MailTestDTO(
        @NotBlank(message = "测试邮箱不能为空")
        @Email(message = "测试邮箱格式不正确") String email) {
}
