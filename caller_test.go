package logger

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetCaller(t *testing.T) {
	result := testGetCallerHelper()

	assert.Equal(t, "TestGetCaller", result)
}

func testGetCallerHelper() string {
	return getCaller()
}

func TestGetCallerDirect(t *testing.T) {
	result := getCaller()

	assert.NotEmpty(t, result)
}

func TestCallerFuncName(t *testing.T) {
	// Test nil function
	result := callerFuncName(nil)
	assert.Equal(t, "", result)

	// Test valid function
	pc, _, _, _ := runtime.Caller(0)
	f := runtime.FuncForPC(pc)
	result = callerFuncName(f)
	assert.Contains(t, result, "TestCallerFuncName")
}

func TestCallerName(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "simple function name",
			input:    "main",
			expected: "main",
		},
		{
			name:     "package.function",
			input:    "main.TestFunction",
			expected: "TestFunction",
		},
		{
			name:     "full path function",
			input:    "github.com/user/repo/package.FunctionName",
			expected: "FunctionName",
		},
		{
			name:     "nested package function",
			input:    "github.com/user/repo/package/subpackage.MethodName",
			expected: "MethodName",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := callerName(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}
