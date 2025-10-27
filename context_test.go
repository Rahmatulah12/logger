package logger

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContextKey_String(t *testing.T) {
	tests := []struct {
		name     string
		key      ContextKey
		expected string
	}{
		{"SupportIdKey", SupportIdKey, "supportId"},
		{"ServiceNameKey", ServiceNameKey, "serviceName"},
		{"ApplicationContextKey", ApplicationContextKey, "application"},
		{"EmptyKey", ContextKey(""), ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.key.String())
		})
	}
}

func TestfromContext(t *testing.T) {
	t.Run("Return value from context successfully", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), SupportIdKey.String(), "SUP123")
		result := fromContext(ctx, SupportIdKey)
		assert.Equal(t, "SUP123", result)
	})

	t.Run("Return empty when ctx is nil", func(t *testing.T) {
		var ctx context.Context
		result := fromContext(ctx, SupportIdKey)
		assert.Equal(t, "", result)
	})

	t.Run("Return empty when key is empty", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), "any", "value")
		result := fromContext(ctx, ContextKey(""))
		assert.Equal(t, "", result)
	})

	t.Run("Return empty when value is not string", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), SupportIdKey.String(), 123)
		result := fromContext(ctx, SupportIdKey)
		assert.Equal(t, "", result)
	})

	t.Run("Return empty when key not found", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), "otherKey", "someValue")
		result := fromContext(ctx, SupportIdKey)
		assert.Equal(t, "", result)
	})
}
