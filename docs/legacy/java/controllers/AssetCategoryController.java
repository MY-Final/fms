package com.myfinal.fms.asset.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.asset.dto.CategoryCreateDTO;
import com.myfinal.fms.asset.dto.CategoryUpdateDTO;
import com.myfinal.fms.asset.service.AssetCategoryService;
import com.myfinal.fms.asset.vo.CategoryVO;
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
 * 资产分类（树）。
 */
@Tag(name = "资产分类", description = "资产分类树维护")
@RestController
@RequestMapping("/api/v1/asset/categories")
@RequiredArgsConstructor
public class AssetCategoryController {

    private final AssetCategoryService assetCategoryService;

    @GetMapping("/tree")
    @SaCheckPermission("asset:category:query")
    public ApiResult<List<CategoryVO>> tree() {
        return ApiResult.ok(assetCategoryService.tree());
    }

    @PostMapping
    @SaCheckPermission("asset:category:add")
    public ApiResult<Long> create(@Valid @RequestBody CategoryCreateDTO dto) {
        return ApiResult.ok(assetCategoryService.create(dto));
    }

    @PutMapping("/{id}")
    @SaCheckPermission("asset:category:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody CategoryUpdateDTO dto) {
        assetCategoryService.update(id, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("asset:category:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        assetCategoryService.delete(id);
        return ApiResult.ok();
    }
}
