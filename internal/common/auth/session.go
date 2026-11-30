package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"fms-go/internal/common/api"

	"github.com/redis/go-redis/v9"
)

const (
	tokenPrefix = "fms:token:"
	userPrefix  = "fms:user:tokens:"
)

// Session 是 Redis 里保存的登录态。一个 token 只绑定一个租户，切租户会重新签发 token。
type Session struct {
	UserID           int64  `json:"userId"`
	TenantID         *int64 `json:"tenantId"`
	PlatformAdmin    bool   `json:"platformAdmin"`
	NeedSelectTenant bool   `json:"needSelectTenant"`
	// 会话元信息，用于「登录设备」列表；旧版本签发的 token 这三项为空。
	IP        string    `json:"ip,omitempty"`
	UserAgent string    `json:"userAgent,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
}

// SessionInfo 是给前端展示的会话摘要，不暴露完整 token。
type SessionInfo struct {
	Key       string   `json:"key"`
	IP        string   `json:"ip"`
	UserAgent string   `json:"userAgent"`
	CreatedAt api.Time `json:"createdAt"`
	Current   bool     `json:"current"`
}

type Store struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewStore(rdb *redis.Client, ttl time.Duration) *Store {
	if ttl <= 0 {
		ttl = 30 * 24 * time.Hour
	}
	return &Store{rdb: rdb, ttl: ttl}
}

// Create 生成 256-bit 随机 token，并写入用户 token 集合，便于改密/重置时全端下线。
func (s *Store) Create(ctx context.Context, session Session) (string, error) {
	if session.CreatedAt.IsZero() {
		session.CreatedAt = time.Now()
	}
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(session)
	if err != nil {
		return "", err
	}
	pipe := s.rdb.TxPipeline()
	pipe.Set(ctx, tokenPrefix+token, payload, s.ttl)
	key := userKey(session.UserID)
	pipe.SAdd(ctx, key, token)
	pipe.Expire(ctx, key, s.ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return "", err
	}
	return token, nil
}

func (s *Store) Get(ctx context.Context, token string) (*Session, error) {
	if token == "" {
		return nil, redis.Nil
	}
	raw, err := s.rdb.Get(ctx, tokenPrefix+token).Result()
	if err != nil {
		return nil, err
	}
	var session Session
	if err := json.Unmarshal([]byte(raw), &session); err != nil {
		return nil, err
	}
	// 活跃续期：与 Sa-Token active-timeout 对齐，访问时刷新 TTL。
	_ = s.rdb.Expire(ctx, tokenPrefix+token, s.ttl).Err()
	_ = s.rdb.Expire(ctx, userKey(session.UserID), s.ttl).Err()
	return &session, nil
}

func (s *Store) Delete(ctx context.Context, token string, session *Session) error {
	pipe := s.rdb.TxPipeline()
	pipe.Del(ctx, tokenPrefix+token)
	if session != nil {
		pipe.SRem(ctx, userKey(session.UserID), token)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// DeleteAllForUser 用于修改密码、重置密码：踢掉该账号全部设备。
func (s *Store) DeleteAllForUser(ctx context.Context, userID int64) error {
	key := userKey(userID)
	tokens, err := s.rdb.SMembers(ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return err
	}
	pipe := s.rdb.TxPipeline()
	for _, token := range tokens {
		pipe.Del(ctx, tokenPrefix+token)
	}
	pipe.Del(ctx, key)
	_, err = pipe.Exec(ctx)
	return err
}

func userKey(userID int64) string { return userPrefix + itoa(userID) }

// Sessions 返回该用户的全部活跃会话摘要，currentToken 对应的那条标记为 current。
func (s *Store) Sessions(ctx context.Context, userID int64, currentToken string) ([]SessionInfo, error) {
	tokens, err := s.rdb.SMembers(ctx, userKey(userID)).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, err
	}
	out := make([]SessionInfo, 0, len(tokens))
	for _, token := range tokens {
		raw, err := s.rdb.Get(ctx, tokenPrefix+token).Result()
		if errors.Is(err, redis.Nil) {
			// token 已过期但集合里还有残留，顺手清掉。
			_ = s.rdb.SRem(ctx, userKey(userID), token).Err()
			continue
		}
		if err != nil {
			return nil, err
		}
		var session Session
		if err := json.Unmarshal([]byte(raw), &session); err != nil {
			continue
		}
		out = append(out, SessionInfo{
			Key:       tokenFingerprint(token),
			IP:        session.IP,
			UserAgent: session.UserAgent,
			CreatedAt: api.Time{Time: session.CreatedAt},
			Current:   token == currentToken,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Time.After(out[j].CreatedAt.Time) })
	return out, nil
}

// DeleteOthers 删除该用户除 currentToken 之外的全部会话，返回踢掉的设备数。
func (s *Store) DeleteOthers(ctx context.Context, userID int64, currentToken string) (int64, error) {
	key := userKey(userID)
	tokens, err := s.rdb.SMembers(ctx, key).Result()
	if err != nil && !errors.Is(err, redis.Nil) {
		return 0, err
	}
	pipe := s.rdb.TxPipeline()
	var removed int64
	for _, token := range tokens {
		if token == currentToken {
			continue
		}
		pipe.Del(ctx, tokenPrefix+token)
		pipe.SRem(ctx, key, token)
		removed++
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return 0, err
	}
	return removed, nil
}

// tokenFingerprint 用 sha256 前 12 位作为会话标识，避免把 token 传给前端。
func tokenFingerprint(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])[:12]
}

func itoa(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	neg := v < 0
	if neg {
		v = -v
	}
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// BearerToken 解析 Authorization: Bearer <token>。
func BearerToken(header string) string {
	header = strings.TrimSpace(header)
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.TrimSpace(parts[1])
	}
	// 兼容旧前端直接把 token 放在 Authorization 里的情况。
	return header
}
