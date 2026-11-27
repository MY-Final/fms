package com.myfinal.fms.note.controller;

import cn.dev33.satoken.annotation.SaCheckPermission;
import com.myfinal.fms.common.api.ApiResult;
import com.myfinal.fms.common.api.PageQuery;
import com.myfinal.fms.common.api.PageResult;
import com.myfinal.fms.note.dto.NoteItemCreateDTO;
import com.myfinal.fms.note.dto.NoteItemQueryDTO;
import com.myfinal.fms.note.dto.NoteItemUpdateDTO;
import com.myfinal.fms.note.service.NoteItemService;
import com.myfinal.fms.note.vo.NoteItemVO;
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

@Tag(name = "记事本", description = "Markdown 笔记")
@RestController
@RequestMapping("/api/v1/notes")
@RequiredArgsConstructor
public class NoteItemController {

    private final NoteItemService noteItemService;

    @GetMapping
    @SaCheckPermission("note:item:query")
    public ApiResult<PageResult<NoteItemVO>> page(@Valid PageQuery page, @Valid NoteItemQueryDTO query) {
        return ApiResult.ok(noteItemService.page(page, query));
    }

    @PostMapping
    @SaCheckPermission("note:item:add")
    public ApiResult<Long> create(@Valid @RequestBody NoteItemCreateDTO dto) {
        return ApiResult.ok(noteItemService.create(dto));
    }

    @PutMapping("/{id}")
    @SaCheckPermission("note:item:edit")
    public ApiResult<Void> update(@PathVariable Long id, @Valid @RequestBody NoteItemUpdateDTO dto) {
        noteItemService.update(id, dto);
        return ApiResult.ok();
    }

    @DeleteMapping("/{id}")
    @SaCheckPermission("note:item:delete")
    public ApiResult<Void> delete(@PathVariable Long id) {
        noteItemService.delete(id);
        return ApiResult.ok();
    }
}
