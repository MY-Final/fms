package com.myfinal.fms.system.vo;

import java.util.List;

/**
 * 登录页"选择空间"用的租户卡片。
 */
public record TenantVO(Long tenantId, String tenantCode, String tenantName, List<String> roles) {
}
