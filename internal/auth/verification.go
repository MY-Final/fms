package auth

import (
	"context"
	"crypto/rand"
	"fmt"
	"log/slog"
	"math/big"
	"time"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/platform/mail"

	"github.com/redis/go-redis/v9"
)

const (
	codeKeyPrefix     = "fms:mail:code:"
	attemptKeyPrefix  = "fms:mail:attempt:"
	cooldownKeyPrefix = "fms:mail:cooldown:"
	dailyKeyPrefix    = "fms:mail:daily:"
	emailKeyPrefix    = "fms:mail:email:"
	ipKeyPrefix       = "fms:mail:ip:"
)

func (s *Service) sendCode(ctx context.Context, scene mail.Scene, email, ip string) error {
	config, err := s.mail.Snapshot(ctx)
	if err != nil {
		return err
	}
	cooldownKey := cooldownKeyPrefix + string(scene) + ":" + email
	acquired, err := s.rdb.SetNX(ctx, cooldownKey, "1", config.Cooldown()).Result()
	if err != nil {
		return err
	}
	if !acquired {
		return appErrors.NewMsg(appErrors.RepeatSubmit, "验证码已发送，请稍后再试")
	}

	day := time.Now().Format("20060102")
	dailyKey := dailyKeyPrefix + day
	emailKey := emailKeyPrefix + day + ":" + email
	ipKey := ""
	if ip != "" {
		ipKey = ipKeyPrefix + day + ":" + ip
	}
	globalCount := s.incr(ctx, dailyKey)
	emailCount := s.incr(ctx, emailKey)
	ipCount := int64(0)
	if ipKey != "" {
		ipCount = s.incr(ctx, ipKey)
	}
	rollback := func() {
		_ = s.rdb.Del(ctx, cooldownKey).Err()
		_ = s.rdb.Del(ctx, codeKeyPrefix+string(scene)+":"+email).Err()
		s.decr(ctx, dailyKey)
		s.decr(ctx, emailKey)
		if ipKey != "" {
			s.decr(ctx, ipKey)
		}
	}
	if globalCount > int64(config.DailyLimit) {
		rollback()
		return appErrors.NewMsg(appErrors.RepeatSubmit, "今日验证码额度已用完，请明天再试")
	}
	if emailCount > int64(config.PerEmailDailyLimit) {
		rollback()
		return appErrors.NewMsg(appErrors.RepeatSubmit, "该邮箱今日发送次数过多，请明天再试")
	}
	if ipKey != "" && ipCount > int64(config.PerIPDailyLimit) {
		rollback()
		return appErrors.NewMsg(appErrors.RepeatSubmit, "当前网络今日发送次数过多，请明天再试")
	}

	code, err := randomCode()
	if err != nil {
		rollback()
		return err
	}
	if err := s.rdb.Set(ctx, codeKeyPrefix+string(scene)+":"+email, code, config.CodeTTL()).Err(); err != nil {
		rollback()
		return err
	}
	_ = s.rdb.Del(ctx, attemptKeyPrefix+string(scene)+":"+email).Err()
	if err := s.mail.SendCode(ctx, email, scene, code); err != nil {
		rollback()
		return err
	}
	return nil
}

func (s *Service) verifyCode(ctx context.Context, scene mail.Scene, email, code string) error {
	config, err := s.mail.Snapshot(ctx)
	if err != nil {
		return err
	}
	codeKey := codeKeyPrefix + string(scene) + ":" + email
	attemptKey := attemptKeyPrefix + string(scene) + ":" + email
	stored, err := s.rdb.Get(ctx, codeKey).Result()
	if err == redis.Nil {
		return appErrors.New(appErrors.CodeExpired)
	}
	if err != nil {
		return err
	}
	if stored != code {
		attempts, err := s.rdb.Incr(ctx, attemptKey).Result()
		if err != nil {
			return err
		}
		if attempts == 1 {
			s.rdb.Expire(ctx, attemptKey, config.CodeTTL())
		}
		if attempts >= int64(config.MaxAttempts) {
			s.rdb.Del(ctx, codeKey, attemptKey)
			return appErrors.New(appErrors.CodeTooManyAttempts)
		}
		return appErrors.New(appErrors.CodeInvalid)
	}
	s.rdb.Del(ctx, codeKey, attemptKey)
	return nil
}

func (s *Service) incr(ctx context.Context, key string) int64 {
	value, err := s.rdb.Incr(ctx, key).Result()
	if err != nil {
		slog.Warn("redis incr failed", "key", key, "error", err.Error())
		return 0
	}
	if value == 1 {
		s.rdb.Expire(ctx, key, 48*time.Hour)
	}
	return value
}

func (s *Service) decr(ctx context.Context, key string) {
	if err := s.rdb.Decr(ctx, key).Err(); err != nil {
		slog.Warn("回滚邮件配额失败", "key", key, "error", err.Error())
	}
}

func randomCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()+100000), nil
}
