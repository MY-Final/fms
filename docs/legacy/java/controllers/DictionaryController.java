package com.myfinal.fms.system.controller;


import io.swagger.v3.oas.annotations.tags.Tag;
import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.system.dto.DictItemCreateDTO;
import com.myfinal.fms.system.dto.DictItemQueryDTO;
import com.myfinal.fms.system.dto.DictItemStatusDTO;
import com.myfinal.fms.system.dto.DictItemUpdateDTO;
import com.myfinal.fms.system.service.DictionaryService;
import com.myfinal.fms.system.vo.DictItemVO;
import com.myfinal.fms.system.vo.DictTypeVO;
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
 * 租户级字典管理：订阅服务商、分类、支付渠道等可运营配置。
 */
@Tag(name = "字典管理", description = "服务商、订阅分类与支付渠道等租户字典")
@RestController
@RequestMapping("/api/v1/system/dict")
@RequiredArgsConstructor
public class DictionaryController {

    private final DictionaryService dictionaryService;

    @GetMapping("/types")
    @SaCheckPermission("system:dict:query")
    public ApiResult<List<DictTypeVO>> types() {
        return ApiResult.ok(dictionaryService.types());
    }

    @GetMapping("/items")
    @SaCheckPermission("system:dict:query")
    public ApiResult<List<DictItemVO>> items(@Valid DictItemQueryDTO query) {
        return ApiResult.ok(dictionaryService.items(query));
    }

    @PostMapping("/items")
    @SaCheckPermission("system:dict:add")
    public ApiResult<Long> create(@Valid @RequestBody DictItemCreateDTO dto) {
        return ApiResult.ok(dictionaryService.create(dto));
    }

    @PutMapping("/items/{id}")
    @SaCheckPermission("system:dict:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody DictItemUpdateDTO dto) {
        dictionaryService.update(id, dto);
        return ApiResult.ok();
    }

    @PutMapping("/items/{id}/status")
    @SaCheckPermission("system:dict:edit")
    public ApiResult<Void> updateStatus(@PathVariable Long id, @Valid @RequestBody DictItemStatusDTO dto) {
        dictionaryService.updateStatus(id, dto.status());
        return ApiResult.ok();
    }

    @DeleteMapping("/items/{id}")
    @SaCheckPermission("system:dict:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        dictionaryService.delete(id);
        return ApiResult.ok();
    }
}
