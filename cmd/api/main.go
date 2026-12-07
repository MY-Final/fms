package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"

	"fms-go/internal/asset"
	"fms-go/internal/auth"
	"fms-go/internal/bill"
	"fms-go/internal/calendar"
	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/common/id"
	"fms-go/internal/common/search"
	"fms-go/internal/common/timeline"
	"fms-go/internal/common/trace"
	"fms-go/internal/config"
	"fms-go/internal/dict"
	"fms-go/internal/globalsearch"
	"fms-go/internal/medical"
	"fms-go/internal/note"
	"fms-go/internal/platform/db"
	"fms-go/internal/platform/mail"
	"fms-go/internal/platform/redis"
	"fms-go/internal/platform/storage"
	"fms-go/internal/relay"
	"fms-go/internal/shopping"
	"fms-go/internal/subscription"
	"fms-go/internal/system"
	"fms-go/internal/tenant"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config failed", "error", err)
		os.Exit(1)
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	if err := db.EnsureDatabase(cfg.MySQL.DSN(), cfg.MySQL.Host, cfg.MySQL.Port,
		cfg.MySQL.User, cfg.MySQL.Password, cfg.MySQL.Database); err != nil {
		slog.Warn("ensure database failed", "error", err)
	}
	migrationsDir := env("MIGRATIONS_DIR", "migrations")
	if err := migrate(cfg, migrationsDir); err != nil {
		slog.Error("database migration failed", "error", err)
		os.Exit(1)
	}
	if len(os.Args) > 1 && os.Args[1] == "migrate" {
		slog.Info("migration completed")
		return
	}

	gdb, err := db.Open(cfg.MySQL.DSN())
	if err != nil {
		slog.Error("open mysql failed", "error", err)
		os.Exit(1)
	}
	rdb, err := redis.New(cfg.Redis.Addr(), cfg.Redis.Password, cfg.Redis.DB)
	if err != nil {
		slog.Error("open redis failed", "error", err)
		os.Exit(1)
	}
	if err := id.Init(cfg.Snowflake.WorkerID, cfg.Snowflake.DatacenterID); err != nil {
		slog.Error("init snowflake failed", "error", err)
		os.Exit(1)
	}

	// platform services
	storageMgr := storage.NewManager(cfg.Storage)
	mailSvc := mail.New(gdb)
	store := cauth.NewStore(rdb, cfg.TokenTTL)

	// system / notification
	mailConfigSvc := system.NewMailConfigService(gdb, mailSvc)
	notifyConfigSvc := system.NewNotificationConfigService(gdb, mailSvc)
	gotifyClient := system.NewGotifyClient()
	inboxSvc := system.NewInboxService(gdb)
	notificationSvc := system.NewNotificationService(gdb, rdb, notifyConfigSvc, mailSvc, gotifyClient, inboxSvc)
	reminderSvc := system.NewReminderService(gdb, rdb, inboxSvc, notificationSvc)
	recycleSvc := system.NewRecycleService(gdb)
	backupSvc := system.NewBackupService(gdb)
	cleanupSvc := system.NewCleanupService(gdb)
	auditSvc := system.NewAuditService(gdb)
	syncConfigSvc := system.NewSyncConfigService(gdb, cfg.EncryptionKey)

	// tenant / auth
	provisionSvc := tenant.NewProvisionService(gdb)
	inviteSvc := tenant.NewInviteService(gdb)
	memberSvc := tenant.NewMemberService(gdb)
	roleSvc := tenant.NewRoleService(gdb)
	tenantHandler := tenant.NewHandler(gdb, memberSvc, roleSvc, inviteSvc,
		tenant.NewInfoService(gdb), tenant.NewLifecycleService(gdb), store)
	authSvc := auth.NewService(gdb, rdb, store, mailSvc, provisionSvc, inviteSvc, notificationSvc)
	authHandler := auth.NewHandler(authSvc, inviteSvc)

	// business modules
	assetItemSvc := asset.NewItemService(gdb)
	assetCategorySvc := asset.NewCategoryService(gdb)
	assetLocationSvc := asset.NewLocationService(gdb)
	attachmentSvc := asset.NewAttachmentService(gdb, assetItemSvc, storageMgr)
	uploadSvc := asset.NewUploadService(gdb, assetItemSvc, storageMgr)
	assetHandler := asset.NewHandler(gdb, assetItemSvc, assetCategorySvc, assetLocationSvc, attachmentSvc, uploadSvc)

	subscriptionItemSvc := subscription.NewItemService(gdb)
	subscriptionPaymentSvc := subscription.NewPaymentService(gdb, subscriptionItemSvc)
	subscriptionHandler := subscription.NewHandler(gdb, subscriptionItemSvc, subscriptionPaymentSvc)

	noteSvc := note.NewService(gdb)
	noteHandler := note.NewHandler(gdb, noteSvc)

	shoppingSvc := shopping.NewService(gdb, assetItemSvc)
	shoppingHandler := shopping.NewHandler(gdb, shoppingSvc)
	billSvc := bill.NewService(gdb)
	billHandler := bill.NewHandler(gdb, billSvc)
	relaySvc := relay.NewService(gdb)
	relayHandler := relay.NewHandler(gdb, relaySvc)
	revenueSvc := relay.NewRevenueService(gdb)
	revenueHandler := relay.NewRevenueHandler(gdb, revenueSvc)
	checkinSvc := relay.NewCheckinService(gdb)
	checkinHandler := relay.NewCheckinHandler(gdb, checkinSvc)
	costSvc := relay.NewCostService(gdb)
	costHandler := relay.NewCostHandler(gdb, costSvc)
	relaySyncSvc := relay.NewSyncService(gdb, syncConfigAdapter{svc: syncConfigSvc}, notificationSvc)
	relaySyncHandler := relay.NewSyncHandler(gdb, relaySyncSvc)
	snapshotSvc := relay.NewSnapshotService(gdb)
	dictHandler := dict.NewHandler(gdb, dict.NewService(gdb))
	medicalMemberSvc := medical.NewMemberService(gdb)
	medicalVisitSvc := medical.NewVisitService(gdb)
	medicalExpenseSvc := medical.NewExpenseService(gdb)
	medicalBodySvc := medical.NewBodyService(gdb)
	medicalHandler := medical.NewHandler(gdb, medicalMemberSvc, medicalVisitSvc, medicalExpenseSvc, medicalBodySvc)

	// 日程联动：各模块按日期提供事件，由日历聚合成统一视图（只读，不落库）。
	calendarSvc := calendar.NewService(gdb)
	calendarTimelineSvc := calendar.NewTimelineService(gdb, []timeline.Provider{
		{Module: "MEDICAL", Label: "医疗健康", Perm: "medical:visit:query", Collect: medicalVisitSvc.Timeline},
		{Module: "MEDICAL", Label: "身材管理", Perm: "medical:body:query", Collect: medicalBodySvc.Timeline},
		{Module: "MEDICAL", Label: "家庭成员", Perm: "medical:member:query", Collect: medicalMemberSvc.Timeline},
		{Module: "SUBSCRIPTION", Label: "会员订阅", Perm: "subscription:item:query", Collect: subscriptionItemSvc.Timeline},
		{Module: "SUBSCRIPTION", Label: "订阅缴费", Perm: "subscription:payment:query", Collect: subscriptionPaymentSvc.Timeline},
		{Module: "BILL", Label: "周期账单", Perm: "bill:item:query", Collect: billSvc.Timeline},
		{Module: "RELAY", Label: "中转充值", Perm: "relay:recharge:query", Collect: relaySvc.Timeline},
		{Module: "SITE", Label: "站点收入", Perm: "relay:revenue:query", Collect: revenueSvc.Timeline},
		{Module: "SITE", Label: "签到奖励", Perm: "relay:checkin:query", Collect: checkinSvc.Timeline},
		{Module: "SITE", Label: "运营成本", Perm: "relay:cost:query", Collect: costSvc.Timeline},
		{Module: "ASSET", Label: "资产", Perm: "asset:item:query", Collect: assetItemSvc.Timeline},
		{Module: "SHOPPING", Label: "购物清单", Perm: "shopping:item:query", Collect: shoppingSvc.Timeline},
	})
	calendarHandler := calendar.NewHandler(gdb, calendarSvc, calendarTimelineSvc)

	globalSearchSvc := globalsearch.NewService(gdb, []globalsearch.ModuleProvider{
		{Module: "asset", Label: "资产", Perm: "asset:item:query", Search: assetItemSvc.Search},
		{Module: "note", Label: "笔记", Perm: "note:item:query", Search: noteSvc.Search},
		{Module: "subscription", Label: "订阅", Perm: "subscription:item:query", Search: subscriptionItemSvc.Search},
		{
			Module: "bill", Label: "账单", Perm: "bill:item:query",
			Search: func(ctx context.Context, keyword string, limit int, _ *cauth.Session) ([]search.Item, error) {
				return billSvc.Search(ctx, keyword, limit)
			},
		},
		{Module: "medical", Label: "就诊", Perm: "medical:visit:query", Search: medicalVisitSvc.Search},
		{Module: "relay", Label: "中转充值", Perm: "relay:recharge:query", Search: relaySvc.Search},
		{Module: "revenue", Label: "站点收入", Perm: "relay:revenue:query", Search: revenueSvc.Search},
		{Module: "checkin", Label: "签到奖励", Perm: "relay:checkin:query", Search: checkinSvc.Search},
		{Module: "cost", Label: "运营成本", Perm: "relay:cost:query", Search: costSvc.Search},
		{Module: "shopping", Label: "购物清单", Perm: "shopping:item:query", Search: shoppingSvc.Search},
		{Module: "calendar", Label: "日程任务", Perm: "calendar:item:query", Search: calendarSvc.Search},
	})
	globalSearchHandler := globalsearch.NewHandler(globalSearchSvc)

	systemHandler := system.NewHandler(gdb, mailConfigSvc, notifyConfigSvc, notificationSvc, auditSvc, syncConfigSvc, inboxSvc, reminderSvc, recycleSvc, backupSvc)

	router := newRouter(cfg, gdb, store)
	v1 := router.Group("/api/v1")
	v1.GET("/health", system.Health(gdb, cfg.AppName))
	authHandler.RegisterRoutes(v1)
	tenantHandler.RegisterRoutes(v1)
	assetHandler.RegisterRoutes(v1)
	subscriptionHandler.RegisterRoutes(v1)
	noteHandler.RegisterRoutes(v1)
	calendarHandler.RegisterRoutes(v1)
	shoppingHandler.RegisterRoutes(v1)
	billHandler.RegisterRoutes(v1)
	relayHandler.RegisterRoutes(v1)
	revenueHandler.RegisterRoutes(v1)
	checkinHandler.RegisterRoutes(v1)
	costHandler.RegisterRoutes(v1)
	relaySyncHandler.RegisterRoutes(v1)
	dictHandler.RegisterRoutes(v1)
	medicalHandler.RegisterRoutes(v1)
	globalSearchHandler.RegisterRoutes(v1)
	systemHandler.RegisterRoutes(v1)

	// 每天 09:00（Asia/Shanghai）检查到期资产、订阅、账单与运营成本。
	loc, _ := time.LoadLocation("Asia/Shanghai")
	scheduler := cron.New(cron.WithLocation(loc))
	_, _ = scheduler.AddFunc("0 9 * * *", func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("每日到期提醒执行失败", "panic", recovered)
			}
		}()
		notificationSvc.NotifyDailyReminders(false)
	})
	// 每分钟检查到期的自定义提醒（Asia/Shanghai）。
	_, _ = scheduler.AddFunc("* * * * *", func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("自定义提醒扫描失败", "panic", recovered)
			}
		}()
		reminderSvc.DispatchDueReminders()
	})
	// 每天 02:00 / 08:00 / 14:00 / 20:00（Asia/Shanghai）自动拉取已开启定时同步的站点收入与签到数据。
	_, _ = scheduler.AddFunc("0 2,8,14,20 * * *", func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("定时自动同步执行失败", "panic", recovered)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		tenantIDs, err := syncConfigSvc.AutoSyncTenantIDs(ctx)
		if err != nil {
			slog.Warn("查询自动同步租户失败", "error", err.Error())
			return
		}
		if len(tenantIDs) > 0 {
			relaySyncSvc.SyncAllForTenants(ctx, tenantIDs)
		}
	})
	// 每天 00:10（Asia/Shanghai）生成前一天的经营快照，含库存结存，供按区间计算消耗口径毛利。
	_, _ = scheduler.AddFunc("10 0 * * *", func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("生成经营快照失败", "panic", recovered)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		count, err := snapshotSvc.RunDate(ctx, time.Now().AddDate(0, 0, -1), true)
		if err != nil {
			slog.Warn("生成经营快照失败", "error", err.Error())
			return
		}
		slog.Info("经营快照生成完成", "tenants", count)
	})
	// 每天 09:05（Asia/Shanghai）检查上游余额，低于阈值或可支撑天数不足时推送通知。
	_, _ = scheduler.AddFunc("5 9 * * *", func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.Error("上游余额预警执行失败", "panic", recovered)
			}
		}()
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		snapshotSvc.CheckInventoryAlerts(ctx, notificationSvc)
	})
	// 每天 03:30（Asia/Shanghai）按保留期清理操作/登录日志与回收站；保留期为 0 时不注册。
	if cfg.LogRetentionDays > 0 || cfg.RecycleRetentionDays > 0 {
		_, _ = scheduler.AddFunc("30 3 * * *", func() {
			defer func() {
				if recovered := recover(); recovered != nil {
					slog.Error("保留期清理执行失败", "panic", recovered)
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer cancel()
			cleanupSvc.RunRetention(ctx, cfg.LogRetentionDays, cfg.RecycleRetentionDays)
		})
	}
	scheduler.Start()

	// 启动时补齐最近 7 天缺失的快照（历史回填不写库存），并记录当天库存基准。
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if count, err := snapshotSvc.Backfill(ctx, 7); err != nil {
			slog.Warn("补齐经营快照失败", "error", err.Error())
		} else if count > 0 {
			slog.Info("补齐经营快照完成", "rows", count)
		}
		if count, err := snapshotSvc.RunDate(ctx, time.Now(), true); err != nil {
			slog.Warn("记录当日库存基准失败", "error", err.Error())
		} else if count > 0 {
			slog.Info("记录当日库存基准完成", "tenants", count)
		}
	}()

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		slog.Info("fms-go started", "addr", server.Addr, "env", cfg.Env)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http server failed", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	slog.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		slog.Warn("graceful shutdown failed", "error", err)
	}
	<-scheduler.Stop().Done()
	_ = rdb.Close()
}

func migrate(cfg *config.Config, dir string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	exists, err := db.HasTable(ctx, cfg.MySQL.DSN(), "sys_user")
	if err != nil {
		return err
	}
	baseline := 0
	if exists {
		baseline = 10
	}
	// 已有库如果已经有 flyway 历史，Migrate 会以历史为准；baseline 只用于历史表为空的情况。
	return db.Migrate(cfg.MySQL.DSN(), dir, baseline)
}

func newRouter(cfg *config.Config, gdb *gorm.DB, store *cauth.Store) *gin.Engine {
	if cfg.Env == "dev" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.New()
	router.MaxMultipartMemory = 32 << 20
	router.Use(trace.Middleware())
	router.Use(cors(cfg.CORSOrigin))
	router.Use(gin.CustomRecovery(func(c *gin.Context, recovered any) {
		slog.Error("panic recovered", "panic", recovered, "path", c.Request.URL.Path)
		api.Fail(c, appErrors.New(appErrors.SystemError))
		c.Abort()
	}))
	router.Use(requestLog())
	router.Use(cauth.Middleware(store))
	router.Use(system.OperationLog(gdb))
	router.NoRoute(func(c *gin.Context) {
		api.Fail(c, appErrors.New(appErrors.ResourceNotFound))
	})
	return router
}

func cors(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		requestOrigin := c.GetHeader("Origin")
		if requestOrigin != "" && (origin == "*" || requestOrigin == origin) {
			c.Header("Access-Control-Allow-Origin", requestOrigin)
			c.Header("Access-Control-Allow-Credentials", "true")
		}
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type,X-Requested-With,X-Trace-Id")
		c.Header("Access-Control-Expose-Headers", "X-Trace-Id")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

// requestLog 每个请求一行结构化日志，带 traceId/userId/tenantId。
func requestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		session := cauth.SessionFrom(c)
		var userID, tenantID int64
		if session != nil {
			userID = session.UserID
			if session.TenantID != nil {
				tenantID = *session.TenantID
			}
		}
		slog.Info("http",
			"traceId", trace.FromGin(c),
			"userId", userID,
			"tenantId", tenantID,
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"durationMs", time.Since(start).Milliseconds(),
		)
	}
}

type syncConfigAdapter struct {
	svc *system.SyncConfigService
}

func (a syncConfigAdapter) DecryptedConfig(ctx context.Context) (relay.SyncCredentials, error) {
	creds, err := a.svc.DecryptedConfig(ctx)
	if err != nil {
		return relay.SyncCredentials{}, err
	}
	return relay.SyncCredentials{
		SiteName:      creds.SiteName,
		BaseURL:       creds.BaseURL,
		AccessToken:   creds.AccessToken,
		APIUserID:     creds.APIUserID,
		ExcludedUsers: creds.ExcludedUsers,
	}, nil
}

func (a syncConfigAdapter) RecordSyncResult(ctx context.Context, status, message string) {
	a.svc.RecordSyncResult(ctx, status, message)
}
