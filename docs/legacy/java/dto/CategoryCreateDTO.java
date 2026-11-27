package com.myfinal.fms.asset.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

/**
 * 新建分类。parentId 为空或 0 表示根分类。
 */
public record CategoryCreateDTO(
        @NotBlank(message = "分类名称不能为空") @Size(max = 64, message = "分类名称最多 64 个字符") String name,
        @Size(max = 32, message = "分类编码最多 32 个字符") String code,
        Long parentId,
        @Size(max = 64, message = "图标最多 64 个字符") String icon,
        Integer sort,
        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
