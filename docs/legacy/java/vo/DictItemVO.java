package com.myfinal.fms.system.vo;

import java.time.LocalDateTime;

public record DictItemVO(
        Long id,
        String dictType,
        String itemValue,
        String itemLabel,
        String color,
        Integer sort,
        Integer status,
        Boolean isSystem,
        String remark,
        LocalDateTime createTime) {
}
