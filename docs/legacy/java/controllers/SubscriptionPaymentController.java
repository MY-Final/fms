package com.myfinal.fms.subscription.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.common.api.PageQuery;
import com.myfinal.fms.common.api.PageResult;
import com.myfinal.fms.subscription.dto.SubscriptionPaymentCreateDTO;
import com.myfinal.fms.subscription.dto.SubscriptionPaymentQueryDTO;
import com.myfinal.fms.subscription.dto.SubscriptionPaymentUpdateDTO;
import com.myfinal.fms.subscription.service.SubscriptionPaymentService;
import com.myfinal.fms.subscription.vo.SubscriptionPaymentVO;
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

/**
 * 订阅费用记录 CRUD。
 */
@Tag(name = "订阅费用", description = "订阅费用记录 CRUD")
@RestController
@RequestMapping("/api/v1/subscription/payments")
@RequiredArgsConstructor
public class SubscriptionPaymentController {

    private final SubscriptionPaymentService subscriptionPaymentService;

    @GetMapping
    @SaCheckPermission("subscription:payment:query")
    public ApiResult<PageResult<SubscriptionPaymentVO>> page(
            @Valid PageQuery page, @Valid SubscriptionPaymentQueryDTO query) {
        return ApiResult.ok(subscriptionPaymentService.page(page, query));
    }

    @PostMapping
    @SaCheckPermission("subscription:payment:add")
    public ApiResult<Long> create(@Valid @RequestBody SubscriptionPaymentCreateDTO dto) {
        return ApiResult.ok(subscriptionPaymentService.create(dto));
    }

    @PutMapping("/{id}")
    @SaCheckPermission("subscription:payment:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody SubscriptionPaymentUpdateDTO dto) {
        subscriptionPaymentService.update(id, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("subscription:payment:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        subscriptionPaymentService.delete(id);
        return ApiResult.ok();
    }
}
