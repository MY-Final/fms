package com.myfinal.fms.system.enums;

/**
 * 可订阅的通知事件。验证码邮件本身不受这里控制，这里控制的是管理员通知。
 */
public enum NotificationEvent {

    USER_REGISTERED("新用户注册", "有新的账号完成注册"),
    PASSWORD_RESET("找回密码", "有账号完成密码重置"),
    ASSET_EXPIRING("资产到期", "资产过期或保修即将到期"),
    SUBSCRIPTION_EXPIRING("订阅到期", "会员订阅即将到期"),
    BILL_DUE("账单缴费", "周期账单即将到期或已逾期");

    private final String label;
    private final String description;

    NotificationEvent(String label, String description) {
        this.label = label;
        this.description = description;
    }

    public String label() {
        return label;
    }

    public String description() {
        return description;
    }
}
