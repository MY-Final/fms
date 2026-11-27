-- =====================================================================
-- V9 · 订阅手续费（CNY）
-- 汇率每天变化，手续费按每次缴费单独记账；amount_cny = 原币金额 × 汇率 + 手续费
-- =====================================================================

ALTER TABLE subscription_item
    ADD COLUMN fee decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '每次缴费手续费（CNY）' AFTER exchange_rate;

ALTER TABLE subscription_payment
    ADD COLUMN fee decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '本次缴费手续费（CNY）' AFTER exchange_rate;
