package lggin

import (
	"bytes"
	"context"
	"logger"

	"github.com/gin-gonic/gin"
)

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (rw *responseBodyWriter) Write(b []byte) (int, error) {
	rw.body.Write(b) // Simpan data respons ke buffer
	return rw.ResponseWriter.Write(b)
}

func LoggerMiddleware(app *logger.Application) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		logT := logger.StartHttpLogger(app)
		logT.SetHttpRequest(c.Request)
		defer logT.WriteLog()

		// Replace response writer to capture the response body
		responseWriter := &responseBodyWriter{
			ResponseWriter: c.Writer,
			body:           bytes.NewBuffer(nil),
		}
		c.Writer = responseWriter

		ctx := c.Request.Context()
		ctx = context.WithValue(ctx, logger.ApplicationContextKey, app)
		c.Request = c.Request.WithContext(ctx)

		c.Next()

		logT.SetResponseCode(c.Writer.Status())
		logT.SetResponseBody(responseWriter.body.String())

		switch c.Writer.Status() {
		case 200, 201, 202:
			logT.SetLogLevel(logger.Info)
		case 400, 401, 402, 403, 404, 405, 413, 415, 419, 422, 429:
			logT.SetLogLevel(logger.Warning)
		case 500, 501, 502, 503, 504, 505:
			logT.SetLogLevel(logger.Error)
		default:
			logT.SetLogLevel(logger.Debug)
		}

	})
}
