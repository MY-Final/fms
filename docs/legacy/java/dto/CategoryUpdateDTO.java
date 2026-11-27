package com.myfinal.fms.asset.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

/**
 * 修改分类：父级不允许变更，避免整棵子树路径失效。
 */
public record CategoryUpdateDTO(
        @NotBlank(message = "分类名称不能为空") @Size(max = 64, message = "分类名称最多 64 个字符") String name,
        @Size(max = 32, message = "分类编码最多 32 个字符") String code,
        @Size(max = 64, message = "图标最多 64 个字符") String icon,
        Integer sort,
        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
