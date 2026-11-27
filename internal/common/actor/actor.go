package actor

import "context"

type ctxKey int

const userKey ctxKey = 0

func WithUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, userKey, userID)
}

func UserID(ctx context.Context) int64 {
	if ctx == nil {
		return 0
	}
	if v, ok := ctx.Value(userKey).(int64); ok {
		return v
	}
	return 0
}
