package com.myfinal.fms.shopping.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import cn.dev33.satoken.annotation.SaMode;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.shopping.dto.ShoppingItemCreateDTO;
import com.myfinal.fms.shopping.dto.ShoppingItemQueryDTO;
import com.myfinal.fms.shopping.dto.ShoppingItemStatusDTO;
import com.myfinal.fms.shopping.dto.ShoppingItemUpdateDTO;
import com.myfinal.fms.shopping.dto.ShoppingStockInDTO;
import com.myfinal.fms.shopping.service.ShoppingItemService;
import com.myfinal.fms.shopping.vo.ShoppingItemVO;
import com.myfinal.fms.shopping.vo.ShoppingSuggestionVO;
import io.swagger.v3.oas.annotations.tags.Tag;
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
 * 购物 / 补货清单。
 */
@Tag(name = "购物清单", description = "家庭共享购物清单、补货建议与入库")
@RestController
@RequestMapping("/api/v1/shopping/items")
@RequiredArgsConstructor
public class ShoppingItemController {

    private final ShoppingItemService shoppingItemService;

    @GetMapping
    @SaCheckPermission("shopping:item:query")
    public ApiResult<List<ShoppingItemVO>> list(@Valid ShoppingItemQueryDTO query) {
        return ApiResult.ok(shoppingItemService.list(query));
    }

    @GetMapping("/suggestions")
    @SaCheckPermission("shopping:item:query")
    public ApiResult<List<ShoppingSuggestionVO>> suggestions() {
        return ApiResult.ok(shoppingItemService.suggestions());
    }

    @PostMapping
    @SaCheckPermission("shopping:item:add")
    public ApiResult<Long> create(@Valid @RequestBody ShoppingItemCreateDTO dto) {
        return ApiResult.ok(shoppingItemService.create(dto));
    }

    @PutMapping("/{id}")
    @SaCheckPermission("shopping:item:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody ShoppingItemUpdateDTO dto) {
        shoppingItemService.update(id, dto);
        return ApiResult.ok();
    }

    @PutMapping("/{id}/status")
    @SaCheckPermission("shopping:item:edit")
    public ApiResult<Void> updateStatus(@PathVariable Long id, @Valid @RequestBody ShoppingItemStatusDTO dto) {
        shoppingItemService.updateStatus(id, dto);
        return ApiResult.ok();
    }

    @PostMapping("/{id}/stock-in")
    @SaCheckPermission(value = {"shopping:item:edit", "asset:item:edit"}, mode = SaMode.AND)
    public ApiResult<Void> stockIn(@PathVariable Long id, @Valid @RequestBody ShoppingStockInDTO dto) {
        shoppingItemService.stockIn(id, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("shopping:item:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        shoppingItemService.delete(id);
        return ApiResult.ok();
    }
}
