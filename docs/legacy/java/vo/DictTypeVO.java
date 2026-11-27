package com.myfinal.fms.system.vo;

public record DictTypeVO(
        String type,
        String label,
        String description,
        long count) {
}
