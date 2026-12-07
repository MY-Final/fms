-- 收入结算：兑换码等第三方渠道的收入先按「待结算」入库，回款后标记 settled_time。
-- 历史数据默认视为已结算，避免一上线出现巨额虚假「未回款」。
ALTER TABLE site_revenue
  ADD COLUMN settled_time datetime(3) NULL DEFAULT NULL COMMENT '回款结算时间, NULL=待结算';

UPDATE site_revenue SET settled_time = received_time WHERE settled_time IS NULL;
