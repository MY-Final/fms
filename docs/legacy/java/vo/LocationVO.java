package com.myfinal.fms.asset.vo;

import java.util.List;

/**
 * 位置树节点。
 */
public record LocationVO(
        Long id,
        Long parentId,
        String name,
        Integer level,
        String path,
        Integer sort,
        String remark,
        List<LocationVO> children) {
}
