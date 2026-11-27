package com.myfinal.fms.asset.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.asset.dto.UploadInitDTO;
import com.myfinal.fms.asset.service.AssetUploadService;
import com.myfinal.fms.asset.vo.UploadInitVO;
import com.myfinal.fms.asset.vo.UploadStatusVO;
import com.myfinal.fms.common.api.ApiResult;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.MediaType;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestPart;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.multipart.MultipartFile;

@Tag(name = "附件分片上传", description = "分片上传、断点续传与秒传")
@RestController
@RequestMapping("/api/v1/asset/attachments/uploads")
@RequiredArgsConstructor
public class AssetUploadController {

    private final AssetUploadService uploadService;

    @PostMapping
    @SaCheckPermission("asset:attachment:upload")
    public ApiResult<UploadInitVO> init(@Valid @RequestBody UploadInitDTO dto) {
        return ApiResult.ok(uploadService.init(dto));
    }

    @GetMapping("/{sessionId}")
    @SaCheckPermission("asset:attachment:upload")
    public ApiResult<UploadStatusVO> status(@PathVariable Long sessionId) {
        return ApiResult.ok(uploadService.status(sessionId));
    }

    @PutMapping(value = "/{sessionId}/parts/{partNumber}",
            consumes = MediaType.MULTIPART_FORM_DATA_VALUE)
    @SaCheckPermission("asset:attachment:upload")
    public ApiResult<Void> uploadPart(@PathVariable Long sessionId,
                                      @PathVariable int partNumber,
                                      @RequestPart("chunk") MultipartFile chunk) {
        uploadService.uploadPart(sessionId, partNumber, chunk);
        return ApiResult.ok();
    }

    @PostMapping("/{sessionId}/complete")
    @SaCheckPermission("asset:attachment:upload")
    public ApiResult<Long> complete(@PathVariable Long sessionId) {
        return ApiResult.ok(uploadService.complete(sessionId));
    }

    @DeleteMapping("/{sessionId}")
    @SaCheckPermission("asset:attachment:upload")
    public ApiResult<Void> abort(@PathVariable Long sessionId) {
        uploadService.abort(sessionId);
        return ApiResult.ok();
    }
}
