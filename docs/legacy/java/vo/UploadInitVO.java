package com.myfinal.fms.asset.vo;

import java.util.List;

public record UploadInitVO(
        Long sessionId,
        boolean instant,
        Long attachmentId,
        long partSize,
        int totalParts,
        List<Integer> uploadedParts,
        String fileName) {
}
