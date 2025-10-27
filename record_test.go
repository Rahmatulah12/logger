package logger

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewRecord(t *testing.T) {
	t.Run("should create Record with initialized fields", func(t *testing.T) {
		// arrange
		mockServiceName := "test-service"
		mockMaskConfigs := []*MaskConfig{
			{Field: "password", MaskType: FullMask},
			{Field: "token", MaskType: PartialMask, ShowFirst: 4, ShowLast: 4},
		}

		// act
		rec := NewRecord(mockServiceName, mockMaskConfigs)

		// assert
		assert.NotNil(t, rec)
		assert.Equal(t, mockServiceName, rec.serviceName)
		assert.Equal(t, mockMaskConfigs, rec.maskConfig)

		assert.NotNil(t, rec.request)
		assert.NotNil(t, rec.response)
		assert.Nil(t, rec.url)
		assert.Nil(t, rec.error)
		assert.Zero(t, rec.status)
		assert.Zero(t, rec.duration)

	})
}

func TestRecord_startTrace(t *testing.T) {
	r := &Record{}
	r.startTrace()
	assert.False(t, r.start.IsZero())

	var nilRecord *Record
	nilRecord.startTrace() // should not panic
}

func TestRecord_endTrace(t *testing.T) {
	r := &Record{}
	time.Sleep(1 * time.Millisecond)
	r.endTrace()
	assert.GreaterOrEqual(t, r.duration, 0)

	r2 := &Record{start: time.Now().Add(-100 * time.Millisecond)}
	r2.endTrace()
	assert.Greater(t, r2.duration, 90)

	var nilRecord *Record
	nilRecord.endTrace() // should not panic
}

func TestRecord_setServiceName(t *testing.T) {
	r := &Record{}
	r.SetServiceName("test-service")
	assert.Equal(t, "test-service", r.serviceName)

	var nilRecord *Record
	nilRecord.SetServiceName("test") // should not panic
}

func TestRecord_setName(t *testing.T) {
	r := &Record{}
	r.SetName("test-name")
	assert.Equal(t, "test-name", r.name)

	var nilRecord *Record
	nilRecord.SetName("test") // should not panic
}

func TestRecord_setSupportId(t *testing.T) {
	r := &Record{}
	r.SetSupportId("support-123")
	assert.Equal(t, "support-123", r.supportId)

	var nilRecord *Record
	nilRecord.SetSupportId("test") // should not panic
}

func TestRecord_setLogLevel(t *testing.T) {
	r := &Record{}
	r.SetLogLevel(Info)
	assert.Equal(t, Info, r.logLevel)

	var nilRecord *Record
	nilRecord.SetLogLevel(Error) // should not panic
}

func TestRecord_setLogType(t *testing.T) {
	r := &Record{}
	r.SetLogType(Api)
	assert.Equal(t, Api, r.logType)

	r.SetLogType("")
	assert.Equal(t, Other, r.logType)

	var nilRecord *Record
	nilRecord.SetLogType(Http) // should not panic
}

func TestRecord_setMethod(t *testing.T) {
	r := &Record{}
	r.SetMethod("GET")
	assert.Equal(t, "GET", r.method)

	var nilRecord *Record
	nilRecord.SetMethod("POST") // should not panic
}

func TestRecord_setUrl(t *testing.T) {
	r := &Record{}
	u, _ := url.Parse("https://example.com")
	r.SetUrl(u)
	assert.Equal(t, u, r.url)

	var nilRecord *Record
	nilRecord.SetUrl(u) // should not panic
}

func TestRecord_setMaskConfig(t *testing.T) {
	r := &Record{}
	config := []*MaskConfig{{Field: "password"}}
	r.SetMaskConfig(config)
	assert.Equal(t, config, r.maskConfig)

	var nilRecord *Record
	nilRecord.SetMaskConfig(config) // should not panic
}

func TestRecord_setRequestBody(t *testing.T) {
	r := &Record{request: &request{}}
	r.SetRequestBody("test body")

	// Test nil body with non-nil record - should return early
	r.SetRequestBody(nil)

	var nilRecord *Record
	nilRecord.SetRequestBody(nil) // should not panic due to early return
}

func TestRecord_setRequestHeader(t *testing.T) {
	r := &Record{request: &request{}}
	header := http.Header{"Content-Type": []string{"application/json"}}
	r.SetRequestHeader(header)
	assert.Equal(t, header, r.request.header)

	var nilRecord *Record
	nilRecord.SetRequestHeader(nil) // should not panic due to early return
}

func TestRecord_setResponseBody(t *testing.T) {
	r := &Record{response: &response{}}
	r.SetResponseBody("response body")

	// Test nil body with non-nil record - should return early
	r.SetResponseBody(nil)

	var nilRecord *Record
	nilRecord.SetResponseBody(nil) // should not panic due to early return
}

func TestRecord_setResponseHeader(t *testing.T) {
	r := &Record{response: &response{}}
	header := http.Header{"Content-Type": []string{"application/json"}}
	r.SetResponseHeader(header)
	assert.Equal(t, header, r.response.header)

	var nilRecord *Record
	nilRecord.SetResponseHeader(nil) // should not panic due to early return
}

func TestRecord_setResponseCode(t *testing.T) {
	r := &Record{}
	r.SetResponseCode(200)
	assert.Equal(t, 200, r.status)

	r.SetResponseCode(0) // should not set
	assert.Equal(t, 200, r.status)

	var nilRecord *Record
	nilRecord.SetResponseCode(404) // should not panic
}

func TestRecord_setHttpRequest(t *testing.T) {
	r := &Record{request: &request{}}
	req, _ := http.NewRequest("POST", "https://example.com/api", strings.NewReader(`{"test":"data"}`))
	req.Header.Set("Content-Type", "application/json")

	r.SetHttpRequest(req)
	assert.Equal(t, "POST", r.method)
	assert.Equal(t, "example.com", r.url.Host)
	assert.NotNil(t, r.request.header)
	assert.NotNil(t, r.request.body)

	var nilRecord *Record
	nilRecord.SetHttpRequest(req) // should not panic
}

func TestRecord_setHttpResponse(t *testing.T) {
	r := &Record{response: &response{}}
	res := &http.Response{
		StatusCode: 200,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(`{"result":"success"}`)),
	}

	r.SetHttpResponse(res)
	assert.Equal(t, 200, r.status)
	assert.NotNil(t, r.response.header)
	assert.NotNil(t, r.response.body)

	var nilRecord *Record
	nilRecord.SetHttpResponse(res) // should not panic
}

func TestRecord_formatLog(t *testing.T) {
	r := &Record{
		serviceName: "test-service",
		name:        "test-name",
		method:      "GET",
		status:      200,
		start:       time.Now(),
		duration:    100,
		logType:     Api,
		supportId:   "support-123",
		error:       errors.New("test error"),
	}

	u, _ := url.Parse("https://example.com/api?param=value")
	r.url = u
	r.request = &request{
		header: http.Header{"Authorization": []string{"Bearer token"}},
		body:   map[string]interface{}{"key": "value"},
	}
	r.response = &response{
		header: http.Header{"Content-Type": []string{"application/json"}},
		body:   map[string]interface{}{"result": "success"},
	}

	fields := r.formatLog()
	assert.NotNil(t, fields)
	assert.Equal(t, "test-service", fields["service"])
	assert.Equal(t, "test-name", fields["name"])
	assert.Equal(t, "GET", fields["method"])
	assert.Equal(t, 200, fields["status"])
	assert.Equal(t, "100 ms", fields["duration"])
	assert.Equal(t, Api, fields["type"])
	assert.Equal(t, "support-123", fields["supportId"])
	assert.Equal(t, "test error", fields["error"])
	assert.NotNil(t, fields["url"])
	assert.NotNil(t, fields["request"])
	assert.NotNil(t, fields["response"])

	var nilRecord *Record
	assert.Nil(t, nilRecord.formatLog())
}

func TestRecord_formatLog_EmptyFields(t *testing.T) {
	r := &Record{}
	fields := r.formatLog()
	assert.NotNil(t, fields)
	assert.Equal(t, "", fields["service"])
	assert.Equal(t, "", fields["name"])
	assert.Equal(t, "", fields["method"])
	assert.Equal(t, 0, fields["status"])
	assert.NotContains(t, fields, "error")
	assert.NotContains(t, fields, "url")
	assert.NotContains(t, fields, "request")
	assert.NotContains(t, fields, "response")
}
