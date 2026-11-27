package com.myfinal.fms.note.dto;

import jakarta.validation.constraints.Size;

public record NoteItemQueryDTO(
        @Size(max = 120, message = "关键词最多 120 个字符") String keyword,
        Boolean pinned) {
}
