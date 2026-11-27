package system

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fms-go/internal/common/notify"
	"fms-go/internal/model"
)

func TestNotificationRuleIndex(t *testing.T) {
	rules := []model.SysNotificationRule{
		{EventType: "USER_REGISTERED", Channel: "EMAIL", Enabled: 1},
		{EventType: "BILL_DUE", Channel: "GOTIFY", Enabled: 0},
	}
	index := indexRules(rules)
	assert.True(t, ruleEnabled(index, notify.EventUserRegistered, "EMAIL"))
	assert.False(t, ruleEnabled(index, notify.EventUserRegistered, "GOTIFY"))
	assert.False(t, ruleEnabled(index, notify.EventBillDue, "GOTIFY"))
	assert.False(t, ruleEnabled(index, notify.EventBillDue, "EMAIL"))
}

func TestNotificationDedupeAcquireRelease(t *testing.T) {
	mini := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	svc := &NotificationService{rdb: rdb}
	ctx := context.Background()

	require.True(t, svc.acquire(ctx, "BILL_DUE:2026-11-27", "EMAIL"))
	require.False(t, svc.acquire(ctx, "BILL_DUE:2026-11-27", "EMAIL"))
	require.True(t, svc.acquire(ctx, "BILL_DUE:2026-11-27", "GOTIFY"))

	svc.release(ctx, "BILL_DUE:2026-11-27", "EMAIL")
	require.True(t, svc.acquire(ctx, "BILL_DUE:2026-11-27", "EMAIL"))
}

func TestNotificationEventMetadataCoversAllEvents(t *testing.T) {
	for _, event := range eventOrder {
		meta, ok := eventMetas[event]
		require.True(t, ok, string(event))
		assert.NotEmpty(t, meta.Label)
		assert.NotEmpty(t, meta.Description)
	}
}
