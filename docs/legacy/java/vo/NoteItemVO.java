package com.myfinal.fms.note.vo;

import java.time.LocalDateTime;

public record NoteItemVO(
        Long id,
        String title,
        String content,
        Boolean pinned,
        LocalDateTime createTime,
        LocalDateTime updateTime) {
}
