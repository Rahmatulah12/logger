package logger

import "context"

type ContextKey string

const (
	SupportIdKey          ContextKey = "supportId"
	ServiceNameKey        ContextKey = "serviceName"
	ApplicationContextKey ContextKey = "application"
)

func (ck ContextKey) String() string {
	return string(ck)
}

func fromContext(ctx context.Context, key ContextKey) string {
	if ctx == nil {
		return ""
	}

	if key.String() == "" {
		return ""
	}

	v, ok := ctx.Value(key.String()).(string)
	if !ok {
		return ""
	}

	return v
}
