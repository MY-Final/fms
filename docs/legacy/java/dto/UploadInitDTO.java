package com.myfinal.fms.asset.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.NotNull;
import jakarta.validation.constraints.Pattern;
import jakarta.validation.constraints.Positive;
import jakarta.validation.constraints.Size;

/**
 * 初始化分片上传：客户端先算 MD5，服务端据此判断秒传/续传。
 */
public record UploadInitDTO(
        @NotBlank(message = "业务类型不能为空")
        @Size(max = 32, message = "业务类型最多 32 个字符") String bizType,
        @NotNull(message = "业务ID不能为空") Long bizId,
        @NotBlank(message = "文件名不能为空")
        @Size(max = 200, message = "文件名最多 200 个字符") String fileName,
        @Positive(message = "文件大小必须大于 0") long fileSize,
        @Size(max = 100, message = "MIME 类型最多 100 个字符") String contentType,
        @NotBlank(message = "文件校验值不能为空")
        @Pattern(regexp = "(?i)[a-f0-9]{32}", message = "文件校验值应为 32 位 MD5") String fileMd5) {
}
