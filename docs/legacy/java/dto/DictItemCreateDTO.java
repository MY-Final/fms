package com.myfinal.fms.system.dto;

import jakarta.validation.constraints.Max;
import jakarta.validation.constraints.Min;
import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

/**
 * 新增字典项。itemValue 留空时使用 itemLabel。
 */
public record DictItemCreateDTO(
        @NotBlank(message = "字典类型不能为空")
        @Size(max = 64, message = "字典类型最多 64 个字符") String dictType,
        @Size(max = 64, message = "业务值最多 64 个字符") String itemValue,
        @NotBlank(message = "名称不能为空")
        @Size(max = 64, message = "名称最多 64 个字符") String itemLabel,
        @Pattern(regexp = "^#[0-9A-Fa-f]{6}$", message = "颜色格式应为 #RRGGBB") String color,
        @Min(value = 0, message = "排序不能小于 0") Integer sort,
        @Min(value = 0, message = "状态非法")
        @Max(value = 1, message = "状态非法") Integer status,
        @Size(max = 255, message = "备注最多 255 个字符") String remark) {
}
