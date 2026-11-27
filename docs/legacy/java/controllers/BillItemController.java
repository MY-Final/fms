package com.myfinal.fms.bill.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.bill.dto.BillItemCreateDTO;
import com.myfinal.fms.bill.dto.BillItemQueryDTO;
import com.myfinal.fms.bill.dto.BillItemUpdateDTO;
import com.myfinal.fms.bill.dto.BillPayDTO;
import com.myfinal.fms.bill.dto.BillStatusDTO;
import com.myfinal.fms.bill.service.BillItemService;
import com.myfinal.fms.bill.vo.BillItemVO;
import com.myfinal.fms.common.api.ApiResult;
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
 * 周期账单 CRUD、暂停/恢复与缴费。
 */
@Tag(name = "周期账单", description = "家庭固定缴费与缴费记录")
@RestController
@RequestMapping("/api/v1/bill/items")
@RequiredArgsConstructor
public class BillItemController {

    private final BillItemService billItemService;

    @GetMapping
    @SaCheckPermission("bill:item:query")
    public ApiResult<List<BillItemVO>> list(@Valid BillItemQueryDTO query) {
        return ApiResult.ok(billItemService.list(query));
    }

    @PostMapping
    @SaCheckPermission("bill:item:add")
    public ApiResult<Long> create(@Valid @RequestBody BillItemCreateDTO dto) {
        return ApiResult.ok(billItemService.create(dto));
    }

    @PutMapping("/{id}")
    @SaCheckPermission("bill:item:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody BillItemUpdateDTO dto) {
        billItemService.update(id, dto);
        return ApiResult.ok();
    }

    @PutMapping("/{id}/status")
    @SaCheckPermission("bill:item:edit")
    public ApiResult<Void> updateStatus(@PathVariable Long id, @Valid @RequestBody BillStatusDTO dto) {
        billItemService.updateStatus(id, dto);
        return ApiResult.ok();
    }

    @PostMapping("/{id}/pay")
    @SaCheckPermission("bill:payment:add")
    public ApiResult<Void> pay(@PathVariable Long id, @Valid @RequestBody BillPayDTO dto) {
        billItemService.pay(id, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("bill:item:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        billItemService.delete(id);
        return ApiResult.ok();
    }
}
