package com.myfinal.fms.asset.vo;

import java.util.List;

/**
 * 分类树节点。
 */
public record CategoryVO(
        Long id,
        Long parentId,
        String name,
        String code,
        Integer level,
        String path,
        String icon,
        Integer sort,
        String remark,
        List<CategoryVO> children) {
}
