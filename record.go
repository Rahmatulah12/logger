package logger

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/sirupsen/logrus"
)

type Record struct {
	serviceName string
	name        string
	supportId   string
	url         *url.URL
	logLevel    LogLevel
	logType     LogType
	method      string
	request     *request
	response    *response
	start       time.Time
	error       error
	status      int
	duration    int
	maskConfig  []*MaskConfig
}

type request struct {
	header http.Header
	body   interface{}
}

type response struct {
	header http.Header
	body   interface{}
}

func NewRecord(serviceName string, maskedConfig []*MaskConfig) *Record {
	record := &Record{
		serviceName: serviceName,
		maskConfig:  maskedConfig,
		request:     new(request),
		response:    new(response),
	}
	record.startTrace()
	return record
}

func (r *Record) startTrace() {
	if r != nil {
		r.start = time.Now()
	}
}

func (r *Record) endTrace() {
	if r != nil {
		if r.start.Equal(time.Time{}) {
			r.start = time.Now()
		}
		r.duration = int(time.Since(r.start).Milliseconds())
	}
}

func (r *Record) SetServiceName(serviceName string) {
	if r == nil {
		return
	}
	r.serviceName = serviceName
}

func (r *Record) SetName(name string) {
	if r == nil {
		return
	}
	r.name = name
}

func (r *Record) SetSupportId(supportId string) {
	if r == nil {
		return
	}
	r.supportId = supportId
}

func (r *Record) SetLogLevel(logLevel LogLevel) {
	if r == nil {
		return
	}
	r.logLevel = logLevel
}

func (r *Record) SetLogType(logType LogType) {
	if r == nil {
		return
	}

	if logType == "" {
		logType = Other
	}

	r.logType = logType
}

func (r *Record) SetMethod(method string) {
	if r == nil {
		return
	}
	r.method = method
}

func (r *Record) SetUrl(url *url.URL) {
	if r == nil {
		return
	}
	r.url = url
}

func (r *Record) SetMaskConfig(maskConfig []*MaskConfig) {
	if r == nil {
		return
	}
	r.maskConfig = maskConfig
}

func (r *Record) SetRequestBody(body interface{}) {
	if r == nil || body == nil {
		return
	}
	r.request.body = decodeBodyToInterface(body)
}

func (r *Record) SetRequestHeader(header http.Header) {
	if r == nil || header == nil {
		return
	}
	r.request.header = header
}

func (r *Record) SetResponseBody(body interface{}) {
	if r == nil || body == nil {
		return
	}
	r.response.body = decodeBodyToInterface(body)
}

func (r *Record) SetResponseHeader(header http.Header) {
	if r == nil || header == nil {
		return
	}
	r.response.header = header
}

func (r *Record) SetResponseCode(status int) {
	if r == nil || status <= 0 {
		return
	}
	r.status = status
}

func (r *Record) SetHttpRequest(req *http.Request) {
	if r == nil || req == nil {
		return
	}

	// set method
	if req.Method != "" {
		r.SetMethod(req.Method)
	}

	// set url
	if req.URL != nil {
		r.SetUrl(req.URL)
	}

	// set header
	if req.Header != nil {
		r.SetRequestHeader(req.Header)
	}

	// set request body
	if req.Body != nil {
		reqBody, err := io.ReadAll(req.Body)
		if err != nil {
			return
		}
		req.Body = io.NopCloser(bytes.NewBuffer(reqBody))
		r.SetRequestBody(reqBody)
	}
}

func (r *Record) SetHttpResponse(res *http.Response) {
	if r == nil || res == nil {
		return
	}

	// set header
	if res.Header != nil {
		r.SetResponseHeader(res.Header)
	}

	// set response body
	if res.Body != nil {
		resBody, err := io.ReadAll(res.Body)
		if err != nil {
			return
		}
		res.Body = io.NopCloser(bytes.NewBuffer(resBody))
		r.SetResponseBody(resBody)
	}

	r.SetResponseCode(res.StatusCode)
}

func (r *Record) formatLog() logrus.Fields {
	if r == nil {
		return nil
	}

	fields := logrus.Fields{
		"service":   r.serviceName,
		"name":      r.name,
		"method":    r.method,
		"status":    r.status,
		"start":     r.start.Format(time.RFC3339),
		"duration":  fmt.Sprintf("%d ms", r.duration),
		"type":      r.logType,
		"supportId": r.supportId,
	}

	if r.error != nil {
		fields["error"] = r.error.Error()
	}

	if r.url != nil {
		fields["url"] = map[string]interface{}{
			"scheme":   r.url.Scheme,
			"host":     r.url.Host,
			"path":     r.url.Path,
			"rawQuery": r.url.RawQuery,
			"query":    r.url.Query(),
		}
	}

	if r.request != nil {
		reqData := make(map[string]interface{})
		if r.request.header != nil {
			reqData["header"] = r.request.header
		}
		if r.request.body != nil {
			reqData["body"] = r.request.body
		}
		if len(reqData) > 0 {
			fields["request"] = reqData
		}
	}

	if r.response != nil {
		resData := make(map[string]interface{})
		if r.response.header != nil {
			resData["header"] = r.response.header
		}
		if r.response.body != nil {
			resData["body"] = r.response.body
		}
		if len(resData) > 0 {
			fields["response"] = resData
		}
	}

	return fields
}

func (r *Record) WriteLog() {
	logger := logrus.New()

	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat:  time.RFC3339,
		PrettyPrint:      false,
		DisableTimestamp: true,
	})

	logger.SetOutput(os.Stdout)

	r.endTrace()
	fields := r.formatLog()

	if len(r.maskConfig) > 0 {
		f := map[string]interface{}(fields)
		maskNestedJSON(f, r.maskConfig)
		fields = f
	}

	entry := logger.WithFields(fields)

	switch r.logLevel {
	case Info:
		entry.Info(Info)
	case Debug:
		entry.Debug(Debug)
	case Warning:
		entry.Warn(Warning)
	case Error:
		entry.Error(Error)
	default:
		entry.Info(Info)
	}
}
