package logger

import (
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
)

type sampleStruct struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type sampleInterface interface {
	GetName() string
}

type sampleImpl struct {
	Name string `json:"name"`
}

func (s sampleImpl) GetName() string {
	return s.Name
}

func TestDecodeBodyToInterface(t *testing.T) {
	t.Run("should return nil for nil input", func(t *testing.T) {
		result := decodeBodyToInterface(nil)
		assert.Nil(t, result)
	})

	t.Run("should decode from string JSON", func(t *testing.T) {
		jsonStr := `{"name":"John","age":30}`
		result := decodeBodyToInterface(jsonStr)
		assert.NotNil(t, result)

		data, ok := result.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "John", data["name"])
		assert.Equal(t, float64(30), data["age"])
	})

	t.Run("should decode from []byte JSON", func(t *testing.T) {
		jsonBytes := []byte(`{"city":"Jakarta","country":"Indonesia"}`)
		result := decodeBodyToInterface(jsonBytes)
		assert.NotNil(t, result)

		data, ok := result.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "Jakarta", data["city"])
	})

	t.Run("should decode from io.Reader", func(t *testing.T) {
		reader := bytes.NewBufferString(`{"status":"ok"}`)
		result := decodeBodyToInterface(reader)
		assert.NotNil(t, result)

		data, ok := result.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "ok", data["status"])
	})

	t.Run("should decode from io.ReadCloser", func(t *testing.T) {
		readCloser := io.NopCloser(bytes.NewBufferString(`{"success":true}`))
		result := decodeBodyToInterface(readCloser)
		assert.NotNil(t, result)

		data, ok := result.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, true, data["success"])
	})

	t.Run("should decode from struct", func(t *testing.T) {
		input := sampleStruct{Name: "Alice", Age: 25}
		result := decodeBodyToInterface(input)
		assert.NotNil(t, result)

		data, ok := result.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "Alice", data["name"])
		assert.Equal(t, float64(25), data["age"])
	})

	t.Run("should decode from interface (struct implementation)", func(t *testing.T) {
		var input sampleInterface = sampleImpl{Name: "Bob"}
		result := decodeBodyToInterface(input)
		assert.NotNil(t, result)

		data, ok := result.(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "Bob", data["name"])
	})

	t.Run("should return nil for unsupported type", func(t *testing.T) {
		result := decodeBodyToInterface(12345)
		assert.Nil(t, result)
	})
}
