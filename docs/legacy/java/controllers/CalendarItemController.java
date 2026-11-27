package com.myfinal.fms.calendar.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.calendar.dto.CalendarItemCreateDTO;
import com.myfinal.fms.calendar.dto.CalendarItemQueryDTO;
import com.myfinal.fms.calendar.dto.CalendarItemUpdateDTO;
import com.myfinal.fms.calendar.dto.CalendarStatusDTO;
import com.myfinal.fms.calendar.service.CalendarItemService;
import com.myfinal.fms.calendar.vo.CalendarItemVO;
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

@Tag(name = "日程任务", description = "月历日程与待办任务")
@RestController
@RequestMapping("/api/v1/calendar/items")
@RequiredArgsConstructor
public class CalendarItemController {

    private final CalendarItemService calendarItemService;

    @GetMapping
    @SaCheckPermission("calendar:item:query")
    public ApiResult<List<CalendarItemVO>> list(@Valid CalendarItemQueryDTO query) {
        return ApiResult.ok(calendarItemService.list(query));
    }

    @PostMapping
    @SaCheckPermission("calendar:item:add")
    public ApiResult<Long> create(@Valid @RequestBody CalendarItemCreateDTO dto) {
        return ApiResult.ok(calendarItemService.create(dto));
    }

    @PutMapping("/{id}")
    @SaCheckPermission("calendar:item:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody CalendarItemUpdateDTO dto) {
        calendarItemService.update(id, dto);
        return ApiResult.ok();
    }

    @PutMapping("/{id}/status")
    @SaCheckPermission("calendar:item:edit")
    public ApiResult<Void> updateStatus(@PathVariable Long id, @Valid @RequestBody CalendarStatusDTO dto) {
        calendarItemService.updateStatus(id, dto.status());
        return ApiResult.ok();
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("calendar:item:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        calendarItemService.delete(id);
        return ApiResult.ok();
    }
}
