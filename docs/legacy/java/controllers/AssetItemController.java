package com.myfinal.fms.asset.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.asset.dto.AssetItemCreateDTO;
import com.myfinal.fms.asset.dto.AssetItemQueryDTO;
import com.myfinal.fms.asset.dto.AssetItemUpdateDTO;
import com.myfinal.fms.asset.dto.AssetStatusUpdateDTO;
import com.myfinal.fms.asset.service.AssetItemService;
import com.myfinal.fms.asset.vo.AssetItemVO;
import com.myfinal.fms.asset.vo.AssetStatsVO;
import com.myfinal.fms.asset.vo.StockLogVO;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.common.api.PageQuery;
import com.myfinal.fms.common.api.PageResult;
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
 * 资产台账 CRUD、状态变更与流水。
 */
@Tag(name = "资产台账", description = "资产 CRUD、状态变更与流水")
@RestController
@RequestMapping("/api/v1/asset/items")
@RequiredArgsConstructor
public class AssetItemController {

    private final AssetItemService assetItemService;

    @GetMapping
    @SaCheckPermission("asset:item:query")
    public ApiResult<PageResult<AssetItemVO>> page(@Valid PageQuery page, @Valid AssetItemQueryDTO query) {
        return ApiResult.ok(assetItemService.page(page, query));
    }

    @GetMapping("/{id}")
    @SaCheckPermission("asset:item:query")
    public ApiResult<AssetItemVO> detail(@PathVariable Long id) {
        return ApiResult.ok(assetItemService.detail(id));
    }

    @GetMapping("/stats")
    @SaCheckPermission("asset:item:query")
    public ApiResult<AssetStatsVO> stats() {
        return ApiResult.ok(assetItemService.stats());
    }

    @PostMapping
    @SaCheckPermission("asset:item:add")
    public ApiResult<Long> create(@Valid @RequestBody AssetItemCreateDTO dto) {
        return ApiResult.ok(assetItemService.create(dto));
    }

    @PutMapping("/{id}")
    @SaCheckPermission("asset:item:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody AssetItemUpdateDTO dto) {
        assetItemService.update(id, dto);
        return ApiResult.ok();
    }

    @PutMapping("/{id}/status")
    @SaCheckPermission("asset:item:edit")
    public ApiResult<Void> updateStatus(@PathVariable Long id, @Valid @RequestBody AssetStatusUpdateDTO dto) {
        assetItemService.updateStatus(id, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("asset:item:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        assetItemService.delete(id);
        return ApiResult.ok();
    }

    @GetMapping("/{id}/logs")
    @SaCheckPermission("asset:log:query")
    public ApiResult<List<StockLogVO>> logs(@PathVariable Long id) {
        return ApiResult.ok(assetItemService.logs(id));
    }
}
