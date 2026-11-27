package com.myfinal.fms.asset.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.asset.dto.LocationCreateDTO;
import com.myfinal.fms.asset.dto.LocationUpdateDTO;
import com.myfinal.fms.asset.service.AssetLocationService;
import com.myfinal.fms.asset.vo.LocationVO;
import com.myfinal.fms.common.api.ApiResult;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.DeleteMapping;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

/**
 * 资产存放位置（树）。
 */
@Tag(name = "存放位置", description = "资产位置树维护")
@RestController
@RequestMapping("/api/v1/asset/locations")
@RequiredArgsConstructor
public class AssetLocationController {

    private final AssetLocationService assetLocationService;

    @GetMapping("/tree")
    @SaCheckPermission("asset:location:query")
    public ApiResult<List<LocationVO>> tree() {
        return ApiResult.ok(assetLocationService.tree());
    }

    @PostMapping
    @SaCheckPermission("asset:location:add")
    public ApiResult<Long> create(@Valid @RequestBody LocationCreateDTO dto) {
        return ApiResult.ok(assetLocationService.create(dto));
    }

    @PutMapping("/{id}")
    @SaCheckPermission("asset:location:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody LocationUpdateDTO dto) {
        assetLocationService.update(id, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("asset:location:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        assetLocationService.delete(id);
        return ApiResult.ok();
    }
}
