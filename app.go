package logger

import (
	"context"

	"github.com/google/uuid"
)

type Application struct {
	serviceName  string
	maskedConfig []*MaskConfig
}

func NewApplicationLogger(serviceName string) *Application {
	if serviceName == "" {
		serviceName = "default-service"
	}

	return &Application{
		serviceName: serviceName,
	}
}

func (a *Application) setMaskedField(conf ...*MaskConfig) *Application {
	// Check if the request object is nil
	if a == nil {
		return nil
	}

	if len(conf) <= 0 {
		return a
	}

	a.maskedConfig = append(a.maskedConfig, conf...)
	return a
}

func (a *Application) SetMaskedFields(configs []*MaskConfig) {
	// Check if the request object is nil
	if a == nil {
		return
	}

	if len(configs) <= 0 {
		return
	}

	a.setMaskedField(configs...)
}

func StartHttpLogger(app *Application) *Record {
	if app == nil {
		return nil
	}

	record := NewRecord(app.serviceName, app.maskedConfig)
	record.SetLogType(Http)
	record.SetName(getCaller())

	return record
}

func StartApiLogger(ctx context.Context, name string) *Record {
	// get application from context
	app := ctx.Value(ApplicationContextKey.String()).(*Application)
	if app == nil {
		app = NewApplicationLogger("default-service")
	}

	record := NewRecord(app.serviceName, app.maskedConfig)
	if name == "" {
		name = getCaller()
	}
	record.SetLogType(Api)
	record.SetName(name)

	// get supportId from context, if empty generate new supportId
	supportId := fromContext(ctx, SupportIdKey)
	if supportId == "" {
		supportId = uuid.NewString()
	}

	record.SetSupportId(supportId)

	return record
}
