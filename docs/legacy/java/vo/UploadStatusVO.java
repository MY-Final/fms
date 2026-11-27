package com.myfinal.fms.asset.vo;

import java.util.List;

public record UploadStatusVO(
        Long sessionId,
        String status,
        Long attachmentId,
        long fileSize,
        long partSize,
        int totalParts,
        List<Integer> uploadedParts,
        String fileName) {
}
