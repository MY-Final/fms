package com.myfinal.fms.relay.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.common.api.PageQuery;
import com.myfinal.fms.common.api.PageResult;
import com.myfinal.fms.relay.dto.RelayRechargeCreateDTO;
import com.myfinal.fms.relay.dto.RelayRechargeQueryDTO;
import com.myfinal.fms.relay.dto.RelayRechargeUpdateDTO;
import com.myfinal.fms.relay.service.RelayRechargeService;
import com.myfinal.fms.relay.vo.RelayRechargeStatsVO;
import com.myfinal.fms.relay.vo.RelayRechargeVO;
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
 * 中转充值台账：只记录进货支出，后续可扩展客户充值收入。
 */
@Tag(name = "中转充值", description = "中转站上游进货充值台账")
@RestController
@RequestMapping("/api/v1/relay/recharges")
@RequiredArgsConstructor
public class RelayRechargeController {

    private final RelayRechargeService relayRechargeService;

    @GetMapping
    @SaCheckPermission("relay:recharge:query")
    public ApiResult<PageResult<RelayRechargeVO>> page(
            @Valid PageQuery page, @Valid RelayRechargeQueryDTO query) {
        return ApiResult.ok(relayRechargeService.page(page, query));
    }

    @GetMapping("/stats")
    @SaCheckPermission("relay:recharge:query")
    public ApiResult<RelayRechargeStatsVO> stats() {
        return ApiResult.ok(relayRechargeService.stats());
    }

    @GetMapping("/platforms")
    @SaCheckPermission("relay:recharge:query")
    public ApiResult<List<String>> platforms() {
        return ApiResult.ok(relayRechargeService.platforms());
    }

    @PostMapping
    @SaCheckPermission("relay:recharge:add")
    public ApiResult<Long> create(@Valid @RequestBody RelayRechargeCreateDTO dto) {
        return ApiResult.ok(relayRechargeService.create(dto));
    }

    @PutMapping("/{id}")
    @SaCheckPermission("relay:recharge:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody RelayRechargeUpdateDTO dto) {
        relayRechargeService.update(id, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("relay:recharge:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        relayRechargeService.delete(id);
        return ApiResult.ok();
    }
}
