package com.myfinal.fms.asset.dto;

import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Size;

/**
 * 资产列表筛选与排序条件（分页参数单独用 PageQuery）。
 *
 * sortBy 只接受服务端白名单内的字段名，sortOrder 只接受 asc / desc，
 * 避免把前端传入的字符串直接拼进 SQL。
 */
public record AssetItemQueryDTO(
        @Size(max = 64, message = "关键词最多 64 个字符") String keyword,
        Long categoryId,
        Long locationId,
        String kind,
        String status,
        @Size(max = 32, message = "排序字段非法") String sortBy,
        @Pattern(regexp = "(?i)asc|desc", message = "排序方向只能是 asc 或 desc") String sortOrder) {
}
