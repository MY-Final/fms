package com.myfinal.fms.asset.vo;

import java.time.LocalDateTime;

public record AttachmentVO(
        Long id,
        String bizType,
        Long bizId,
        String fileName,
        long fileSize,
        String contentType,
        String fileMd5,
        String storageProvider,
        String url,
        String downloadUrl,
        LocalDateTime createTime) {
}
