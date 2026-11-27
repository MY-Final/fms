package com.myfinal.fms.subscription.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.common.api.PageQuery;
import com.myfinal.fms.common.api.PageResult;
import com.myfinal.fms.subscription.dto.SubscriptionItemCreateDTO;
import com.myfinal.fms.subscription.dto.SubscriptionItemQueryDTO;
import com.myfinal.fms.subscription.dto.SubscriptionItemUpdateDTO;
import com.myfinal.fms.subscription.dto.SubscriptionRenewDTO;
import com.myfinal.fms.subscription.dto.SubscriptionStatusUpdateDTO;
import com.myfinal.fms.subscription.service.SubscriptionItemService;
import com.myfinal.fms.subscription.vo.SubscriptionItemVO;
import com.myfinal.fms.subscription.vo.SubscriptionPaymentVO;
import com.myfinal.fms.subscription.vo.SubscriptionStatsVO;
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
 * 会员订阅 CRUD、状态变更、续费与费用查询。
 */
@Tag(name = "会员订阅", description = "订阅 CRUD、续费、状态与费用查询")
@RestController
@RequestMapping("/api/v1/subscription/items")
@RequiredArgsConstructor
public class SubscriptionItemController {

    private final SubscriptionItemService subscriptionItemService;

    @GetMapping
    @SaCheckPermission("subscription:item:query")
    public ApiResult<PageResult<SubscriptionItemVO>> page(
            @Valid PageQuery page, @Valid SubscriptionItemQueryDTO query) {
        return ApiResult.ok(subscriptionItemService.page(page, query));
    }

    @GetMapping("/stats")
    @SaCheckPermission("subscription:item:query")
    public ApiResult<SubscriptionStatsVO> stats() {
        return ApiResult.ok(subscriptionItemService.stats());
    }

    @GetMapping("/{id}")
    @SaCheckPermission("subscription:item:query")
    public ApiResult<SubscriptionItemVO> detail(@PathVariable Long id) {
        return ApiResult.ok(subscriptionItemService.detail(id));
    }

    @GetMapping("/{id}/payments")
    @SaCheckPermission("subscription:payment:query")
    public ApiResult<List<SubscriptionPaymentVO>> payments(@PathVariable Long id) {
        return ApiResult.ok(subscriptionItemService.payments(id));
    }

    @PostMapping
    @SaCheckPermission("subscription:item:add")
    public ApiResult<Long> create(@Valid @RequestBody SubscriptionItemCreateDTO dto) {
        return ApiResult.ok(subscriptionItemService.create(dto));
    }

    @PutMapping("/{id}")
    @SaCheckPermission("subscription:item:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody SubscriptionItemUpdateDTO dto) {
        subscriptionItemService.update(id, dto);
        return ApiResult.ok();
    }

    @PutMapping("/{id}/status")
    @SaCheckPermission("subscription:item:edit")
    public ApiResult<Void> updateStatus(@PathVariable Long id, @Valid @RequestBody SubscriptionStatusUpdateDTO dto) {
        subscriptionItemService.updateStatus(id, dto);
        return ApiResult.ok();
    }

    @PostMapping("/{id}/renew")
    @SaCheckPermission("subscription:item:edit")
    public ApiResult<Void> renew(@PathVariable Long id, @Valid @RequestBody SubscriptionRenewDTO dto) {
        subscriptionItemService.renew(id, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("subscription:item:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        subscriptionItemService.delete(id);
        return ApiResult.ok();
    }
}
