package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record DictItemQueryDTO(
        @NotBlank(message = "字典类型不能为空") String dictType,
        @Size(max = 64, message = "关键词最多 64 个字符") String keyword,
        Boolean includeDisabled) {
}
