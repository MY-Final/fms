package auth

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/platform/mail"
)

type fakeMail struct {
	config mail.Config
	sent   []string
}

func (f *fakeMail) Snapshot(context.Context) (mail.Config, error) { return f.config, nil }
func (f *fakeMail) SendCode(_ context.Context, _ string, _ mail.Scene, code string) error {
	f.sent = append(f.sent, code)
	return nil
}

func newVerificationService(t *testing.T) (*Service, *miniredis.Miniredis, *fakeMail) {
	t.Helper()
	mini := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	fake := &fakeMail{config: mail.Config{
		Enabled: false, FromAddress: "a@b.com", BaseURL: "https://api.resend.com",
		DailyLimit: 3, PerEmailDailyLimit: 2, PerIPDailyLimit: 2,
		CooldownSeconds: 60, CodeTTLSeconds: 600, MaxAttempts: 3,
	}}
	return &Service{rdb: rdb, mail: fake}, mini, fake
}

func TestVerificationCodeSendAndVerify(t *testing.T) {
	svc, mini, fake := newVerificationService(t)
	ctx := context.Background()
	require.NoError(t, svc.sendCode(ctx, mail.SceneRegister, "a@example.com", "1.1.1.1"))

	stored, err := svc.rdb.Get(ctx, codeKeyPrefix+"REGISTER:a@example.com").Result()
	require.NoError(t, err)
	assert.Len(t, stored, 6)
	require.Len(t, fake.sent, 1)
	assert.Equal(t, stored, fake.sent[0])

	// 冷却期内重复发送
	err = svc.sendCode(ctx, mail.SceneRegister, "a@example.com", "1.1.1.1")
	var biz *appErrors.BizError
	require.ErrorAs(t, err, &biz)
	assert.Equal(t, appErrors.RepeatSubmit.Code, biz.Code)

	// 错误验证码累计到上限后作废
	mini.FastForward(61 * time.Second)
	require.Error(t, svc.verifyCode(ctx, mail.SceneRegister, "a@example.com", "000000"))
	assert.Error(t, svc.verifyCode(ctx, mail.SceneRegister, "a@example.com", "111111"))

	// 第三次错误直接提示错误次数过多
	err = svc.verifyCode(ctx, mail.SceneRegister, "a@example.com", "222222")
	require.ErrorAs(t, err, &biz)
	assert.Equal(t, appErrors.CodeTooManyAttempts.Code, biz.Code)

	// 重新发码后正确验证码一次性通过
	require.NoError(t, svc.sendCode(ctx, mail.SceneRegister, "a@example.com", "1.1.1.1"))
	code, err := svc.rdb.Get(ctx, codeKeyPrefix+"REGISTER:a@example.com").Result()
	require.NoError(t, err)
	require.NoError(t, svc.verifyCode(ctx, mail.SceneRegister, "a@example.com", code))
	err = svc.verifyCode(ctx, mail.SceneRegister, "a@example.com", code)
	require.ErrorAs(t, err, &biz)
	assert.Equal(t, appErrors.CodeExpired.Code, biz.Code)
}

func TestVerificationCodeExpires(t *testing.T) {
	svc, mini, _ := newVerificationService(t)
	ctx := context.Background()
	require.NoError(t, svc.sendCode(ctx, mail.SceneResetPassword, "expire@example.com", "2.2.2.2"))
	mini.FastForward(601 * time.Second)
	err := svc.verifyCode(ctx, mail.SceneResetPassword, "expire@example.com", "123456")
	var biz *appErrors.BizError
	require.ErrorAs(t, err, &biz)
	assert.Equal(t, appErrors.CodeExpired.Code, biz.Code)
}

func TestVerificationCodeDailyLimit(t *testing.T) {
	svc, mini, fake := newVerificationService(t)
	ctx := context.Background()
	fake.config.PerEmailDailyLimit = 1
	require.NoError(t, svc.sendCode(ctx, mail.SceneRegister, "limit@example.com", "3.3.3.3"))
	mini.FastForward(61 * time.Second)
	err := svc.sendCode(ctx, mail.SceneRegister, "limit@example.com", "3.3.3.3")
	var biz *appErrors.BizError
	require.ErrorAs(t, err, &biz)
	assert.Equal(t, appErrors.RepeatSubmit.Code, biz.Code)
}
