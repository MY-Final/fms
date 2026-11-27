package com.myfinal.fms.asset.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.asset.dto.AttachmentQueryDTO;
import com.myfinal.fms.asset.service.AssetAttachmentService;
import com.myfinal.fms.asset.vo.AttachmentVO;
import com.myfinal.fms.common.api.ApiResult;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.http.MediaType;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RequestPart;
import org.springframework.web.bind.annotation.RestController;
import org.springframework.web.multipart.MultipartFile;

import java.util.List;

@Tag(name = "附件", description = "资产发票、实拍图与说明书")
@RestController
@RequestMapping("/api/v1/asset/attachments")
@RequiredArgsConstructor
public class AssetAttachmentController {

    private final AssetAttachmentService attachmentService;

    @GetMapping
    @SaCheckPermission("asset:attachment:query")
    public ApiResult<List<AttachmentVO>> list(@Valid AttachmentQueryDTO query) {
        return ApiResult.ok(attachmentService.list(query));
    }

    @PostMapping(consumes = MediaType.MULTIPART_FORM_DATA_VALUE)
    @SaCheckPermission("asset:attachment:upload")
    public ApiResult<Long> upload(@RequestPart("file") MultipartFile file,
                                  @RequestParam("bizType") String bizType,
                                  @RequestParam("bizId") Long bizId) {
        return ApiResult.ok(attachmentService.upload(bizType, bizId, file));
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("asset:attachment:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        attachmentService.delete(id);
        return ApiResult.ok();
    }
}
