package system

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fms-go/internal/common/api"
	cauth "fms-go/internal/common/auth"
	"fms-go/internal/common/notify"
	"fms-go/internal/model"
)

func TestWeComSenderPayloadAndErrCode(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
	}))
	defer srv.Close()

	sender := NewWeComSender()
	err := sender.Send(context.Background(), Settings{WecomWebhook: srv.URL}, "测试标题", "测试内容")
	require.NoError(t, err)
	assert.Equal(t, "markdown", gotBody["msgtype"])
	md := gotBody["markdown"].(map[string]any)
	assert.Equal(t, "**测试标题**\n测试内容", md["content"])

	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"errcode":93000,"errmsg":"invalid webhook"}`))
	}))
	defer failSrv.Close()
	err = sender.Send(context.Background(), Settings{WecomWebhook: failSrv.URL}, "t", "m")
	require.Error(t, err)
}

func TestTelegramSenderEscapesHTML(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	sender := &TelegramSender{client: srv.Client(), baseURL: srv.URL}
	err := sender.Send(context.Background(), Settings{
		TelegramBotToken: "123:abc",
		TelegramChatID:   "-100999",
	}, "<b>Title</b>", "a < b & c > d")
	require.NoError(t, err)
	assert.Equal(t, "/bot123:abc/sendMessage", gotPath)
	assert.Equal(t, "HTML", gotBody["parse_mode"])
	assert.Equal(t, "-100999", gotBody["chat_id"])
	assert.Equal(t, "<b>&lt;b&gt;Title&lt;/b&gt;</b>\na &lt; b &amp; c &gt; d", gotBody["text"])
}

func TestBarkAndNtfySenders(t *testing.T) {
	var barkPath string
	var barkBody map[string]any
	barkSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		barkPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &barkBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer barkSrv.Close()

	bark := NewBarkSender()
	require.NoError(t, bark.Send(context.Background(), Settings{
		BarkURL:       barkSrv.URL,
		BarkDeviceKey: "my-key",
	}, "Bark标题", "Bark内容"))
	assert.Equal(t, "/my-key", barkPath)
	assert.Equal(t, "FMS", barkBody["group"])
	assert.Equal(t, "Bark标题", barkBody["title"])
	assert.Equal(t, "Bark内容", barkBody["body"])

	var ntfyAuth, ntfyTitle, ntfyBody, ntfyPath string
	ntfySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ntfyPath = r.URL.Path
		ntfyAuth = r.Header.Get("Authorization")
		ntfyTitle = r.Header.Get("Title")
		raw, _ := io.ReadAll(r.Body)
		ntfyBody = string(raw)
		w.WriteHeader(http.StatusOK)
	}))
	defer ntfySrv.Close()

	ntfy := NewNtfySender()
	require.NoError(t, ntfy.Send(context.Background(), Settings{
		NtfyServer: ntfySrv.URL,
		NtfyTopic:  "fms-alerts",
		NtfyToken:  "tk_secret",
	}, "ntfy 标题\n换行", "ntfy 正文"))
	assert.Equal(t, "/fms-alerts", ntfyPath)
	assert.Equal(t, "Bearer tk_secret", ntfyAuth)
	assert.Equal(t, "ntfy 标题 换行", ntfyTitle)
	assert.Equal(t, "ntfy 正文", ntfyBody)
}

func TestWebhookSenderHMACSignature(t *testing.T) {
	var gotSig string
	var gotRaw []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSig = r.Header.Get("X-FMS-Signature")
		gotRaw, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	wh := NewWebhookSender()
	ctx := withNotifyEvent(context.Background(), string(notify.EventMedicalFollowUp))
	require.NoError(t, wh.Send(ctx, Settings{
		WebhookURL:    srv.URL,
		WebhookSecret: "top-secret",
	}, "复诊提醒", "明天上午复诊"))

	assert.Equal(t, SignWebhook(gotRaw, "top-secret"), gotSig)
	var body map[string]any
	require.NoError(t, json.Unmarshal(gotRaw, &body))
	assert.Equal(t, "MEDICAL_FOLLOW_UP", body["event"])
	assert.Equal(t, "复诊提醒", body["title"])
	assert.Equal(t, "明天上午复诊", body["message"])
	assert.NotEmpty(t, body["timestamp"])
}

func TestComputeNextReminderFire(t *testing.T) {
	base := time.Date(2026, 11, 29, 9, 30, 0, 0, shanghaiLoc)

	_, keep := computeNextReminderFire(base, "NONE", nil, shanghaiLoc)
	assert.False(t, keep)

	next, keep := computeNextReminderFire(base, "DAILY", nil, shanghaiLoc)
	assert.True(t, keep)
	assert.Equal(t, time.Date(2026, 11, 30, 9, 30, 0, 0, shanghaiLoc), next)

	next, keep = computeNextReminderFire(base, "WEEKLY", nil, shanghaiLoc)
	assert.True(t, keep)
	assert.Equal(t, time.Date(2026, 12, 6, 9, 30, 0, 0, shanghaiLoc), next)

	next, keep = computeNextReminderFire(base, "MONTHLY", nil, shanghaiLoc)
	assert.True(t, keep)
	assert.Equal(t, time.Date(2026, 12, 29, 9, 30, 0, 0, shanghaiLoc), next)

	next, keep = computeNextReminderFire(base, "YEARLY", nil, shanghaiLoc)
	assert.True(t, keep)
	assert.Equal(t, time.Date(2027, 11, 29, 9, 30, 0, 0, shanghaiLoc), next)

	until := time.Date(2026, 11, 29, 0, 0, 0, 0, shanghaiLoc)
	_, keep = computeNextReminderFire(base, "DAILY", &until, shanghaiLoc)
	assert.False(t, keep)

	untilNext := time.Date(2026, 11, 30, 0, 0, 0, 0, shanghaiLoc)
	next, keep = computeNextReminderFire(base, "DAILY", &untilNext, shanghaiLoc)
	assert.True(t, keep)
	assert.Equal(t, time.Date(2026, 11, 30, 9, 30, 0, 0, shanghaiLoc), next)
}

func TestRuleMatrixAndSecretUpdate(t *testing.T) {
	rules := []model.SysNotificationRule{
		{EventType: "MEDICAL_FOLLOW_UP", Channel: "WECOM", Enabled: 1},
		{EventType: "CUSTOM_REMINDER", Channel: "EMAIL", Enabled: 1},
		{EventType: "CUSTOM_REMINDER", Channel: "WEBHOOK", Enabled: 1},
	}
	vos := buildRuleVOs(indexRules(rules))
	require.Len(t, vos, len(eventOrder))

	byEvent := map[string]NotificationRuleVO{}
	for _, vo := range vos {
		byEvent[vo.EventType] = vo
		assert.Len(t, vo.Channels, len(allChannels))
	}
	assert.True(t, byEvent["MEDICAL_FOLLOW_UP"].Channels["WECOM"])
	assert.False(t, byEvent["MEDICAL_FOLLOW_UP"].Channels["EMAIL"])
	assert.True(t, byEvent["CUSTOM_REMINDER"].EmailEnabled)
	assert.True(t, byEvent["CUSTOM_REMINDER"].Channels["WEBHOOK"])

	oldVal := "existing-secret"
	assert.Equal(t, &oldVal, applySecret(&oldVal, "", false))
	newVal := "new-secret"
	assert.Equal(t, &newVal, applySecret(&oldVal, " new-secret ", false))
	assert.Nil(t, applySecret(&oldVal, "ignored", true))

	err := validateNotificationUpdate(NotificationUpdateDTO{WecomWebhook: "ftp://bad"})
	require.Error(t, err)
	require.NoError(t, validateNotificationUpdate(NotificationUpdateDTO{
		WecomWebhook: "https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=x",
		WebhookURL:   "http://127.0.0.1:9000/hook",
	}))
}

func TestInboxAndReminderLocksAndAuthGuards(t *testing.T) {
	mini := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mini.Addr()})

	notifySvc := &NotificationService{rdb: rdb}
	ctx := context.Background()
	require.True(t, notifySvc.acquireInboxDaily(ctx, 1, notify.EventMedicalFollowUp, "2026-11-29"))
	require.False(t, notifySvc.acquireInboxDaily(ctx, 1, notify.EventMedicalFollowUp, "2026-11-29"))
	require.True(t, notifySvc.acquireInboxDaily(ctx, 2, notify.EventMedicalFollowUp, "2026-11-29"))

	remSvc := &ReminderService{rdb: rdb}
	fireAt := time.Date(2026, 11, 29, 10, 0, 0, 0, shanghaiLoc)
	require.True(t, remSvc.acquireReminderLock(ctx, 1001, fireAt))
	require.False(t, remSvc.acquireReminderLock(ctx, 1001, fireAt))

	inboxSvc := NewInboxService(nil)
	_, err := inboxSvc.UnreadCount(ctx, nil)
	require.Error(t, err)
	_, err = inboxSvc.Page(ctx, api.PageQuery{Current: 1, Size: 10}, InboxQuery{}, &cauth.Session{UserID: 1})
	require.Error(t, err)
}
