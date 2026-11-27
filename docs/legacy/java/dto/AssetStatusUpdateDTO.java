package com.myfinal.fms.asset.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

/**
 * 状态变更：单独接口，便于写流水与后续流转校验。
 */
public record AssetStatusUpdateDTO(
        @NotBlank(message = "状态不能为空")
        @Pattern(
                regexp = "IN_USE|IDLE|LENT|REPAIRING|SOLD|SCRAPPED|LOST|DEPLETED",
                message = "资产状态不合法")
        String status,

        @Size(max = 500, message = "备注最多 500 个字符") String remark) {
}
