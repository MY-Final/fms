-- =====================================================================
-- V26 · 站点收入增加活动批次（活动归因）
-- 用于把一笔收入挂到某次营销活动上，活动结束按批次统计效果。
-- =====================================================================

ALTER TABLE site_revenue
    ADD COLUMN campaign varchar(64) NULL DEFAULT NULL COMMENT '活动批次,如 双十二2026', 
    ADD KEY idx_tenant_campaign (tenant_id, campaign, deleted);
