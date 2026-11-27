package com.myfinal.fms.note.dto;

import jakarta.validation.constraints.NotBlank;
import jakarta.validation.constraints.Size;

public record NoteItemCreateDTO(
        @NotBlank(message = "标题不能为空")
        @Size(max = 120, message = "标题最多 120 个字符") String title,
        @Size(max = 200000, message = "内容过长") String content,
        Boolean pinned) {
}
