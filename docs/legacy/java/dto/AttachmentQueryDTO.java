package com.myfinal.fms.asset.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Size;

/**
 * 附件查询条件：当前只支持资产（ASSET_ITEM）。
 */
public record AttachmentQueryDTO(
        @NotBlank(message = "业务类型不能为空")
        @Size(max = 32, message = "业务类型最多 32 个字符") String bizType,
        @NotNull(message = "业务ID不能为空") Long bizId) {
}
