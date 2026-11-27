package com.myfinal.fms.asset.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

/**
 * 修改位置：父级不允许变更。
 */
public record LocationUpdateDTO(
        @NotBlank(message = "位置名称不能为空") @Size(max = 64, message = "位置名称最多 64 个字符") String name,
        Integer sort,
        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
