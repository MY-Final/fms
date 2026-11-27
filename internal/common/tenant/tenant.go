package tenant

import "context"

type ctxKey int

const (
	tenantKey ctxKey = iota
	ignoreKey
	withDeletedKey
)

func WithTenant(ctx context.Context, tenantID int64) context.Context {
	return context.WithValue(ctx, tenantKey, tenantID)
}

func FromContext(ctx context.Context) (int64, bool) {
	if ctx == nil {
		return 0, false
	}
	if v, ok := ctx.Value(tenantKey).(int64); ok && v > 0 {
		return v, true
	}
	return 0, false
}

// WithIgnore 用于平台级跨租户操作：期间不自动注入 tenant_id，也不校验租户上下文。
func WithIgnore(ctx context.Context) context.Context {
	return context.WithValue(ctx, ignoreKey, true)
}

func Ignored(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(ignoreKey).(bool)
	return v
}

// WithDeleted 用于确实需要看到已删除行的内部场景（默认一律只看 deleted=0）。
func WithDeleted(ctx context.Context) context.Context {
	return context.WithValue(ctx, withDeletedKey, true)
}

func IncludeDeleted(ctx context.Context) bool {
	if ctx == nil {
		return false
	}
	v, _ := ctx.Value(withDeletedKey).(bool)
	return v
}
