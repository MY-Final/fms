package com.myfinal.fms.system.vo;

import java.time.LocalDateTime;

/**
 * 邀请预览（注册页展示"你被邀请加入哪个空间、什么角色"），不含敏感信息。
 */
public record InvitePreviewVO(String tenantName, String roleName, LocalDateTime expireTime) {
}
