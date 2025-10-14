package utils

import "context"

type key = str
type str struct {
	val string
}

const (
	appKey   = "app"
	reqIdKey = "X-Request-ID"
)

func ContextWithApp(ctx context.Context, app string) context.Context {
	return context.WithValue(ctx, key{appKey}, str{val: app})
}

func ContextApp(ctx context.Context) (string, bool) {
	val, ok := ctx.Value(key{appKey}).(str)
	if ok {
		return val.val, ok
	}
	return "", ok
}

func ContextWithRequestID(ctx context.Context, reqID string) context.Context {
	return context.WithValue(ctx, key{reqIdKey}, str{val: reqID})
}

func ContextRequestID(ctx context.Context) (string, bool) {
	val, ok := ctx.Value(key{reqIdKey}).(str)
	if ok {
		return val.val, ok
	}
	return "", ok
}
