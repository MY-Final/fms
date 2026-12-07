-- 每日经营快照：把收入/赠送/充值/运维成本/库存结存按天固化下来，
-- 让「消耗口径毛利」可以按月份计算（期初库存 + 期间充值 − 期末库存 = 期间消耗成本）。
CREATE TABLE IF NOT EXISTS relay_daily_snapshot (
  id                 bigint        NOT NULL              COMMENT '主键(雪花ID)',
  tenant_id          bigint        NOT NULL              COMMENT '租户ID',
  snapshot_date      date          NOT NULL              COMMENT '快照日期(自然日, Asia/Shanghai)',
  revenue_cny        decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '当日实收(已收款且实收>0, 不含赠送)',
  grant_cny          decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '当日赠送/补偿额度面值(实收为0但有发放额度, 不含订阅)',
  recharge_cny       decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '当日上游充值支出(已支付)',
  opex_cny           decimal(12,2) NOT NULL DEFAULT 0.00 COMMENT '当日运维成本',
  inventory_cny      decimal(12,2) NULL DEFAULT NULL     COMMENT '快照时点库存结存; NULL=当日未记录(历史回填不写入)',
  order_count        int           NOT NULL DEFAULT 0    COMMENT '当日收款笔数',
  customer_count     int           NOT NULL DEFAULT 0    COMMENT '当日下单客户数',
  new_customer_count int           NOT NULL DEFAULT 0    COMMENT '当日新客数(历史上首次下单)',
  create_by          bigint        NOT NULL DEFAULT 0    COMMENT '创建人',
  create_time        datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
  update_by          bigint        NOT NULL DEFAULT 0    COMMENT '更新人',
  update_time        datetime(3)   NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
  deleted            tinyint       NOT NULL DEFAULT 0    COMMENT '逻辑删除 0=正常 1=已删除',
  PRIMARY KEY (id),
  UNIQUE KEY uk_relay_daily_snapshot (tenant_id, snapshot_date)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='每日经营快照';
