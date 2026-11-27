package com.myfinal.fms.bill.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.bill.dto.BillPaymentQueryDTO;
import com.myfinal.fms.bill.service.BillItemService;
import com.myfinal.fms.bill.vo.BillPaymentVO;
import com.myfinal.fms.common.api.ApiResult;
import io.swagger.v3.oas.annotations.tags.Tag;
import jakarta.validation.Valid;
import lombok.RequiredArgsConstructor;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.List;

/**
 * 账单缴费记录查询。
 */
@Tag(name = "账单缴费记录", description = "按账单/关键词查询缴费历史")
@RestController
@RequestMapping("/api/v1/bill/payments")
@RequiredArgsConstructor
public class BillPaymentController {

    private final BillItemService billItemService;

    @GetMapping
    @SaCheckPermission("bill:item:query")
    public ApiResult<List<BillPaymentVO>> history(@Valid BillPaymentQueryDTO query) {
        return ApiResult.ok(billItemService.history(query));
    }
}
