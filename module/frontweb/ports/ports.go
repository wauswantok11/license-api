package ports

import (
	"license-api/config"
)

type Repository interface {
	Module() string
	AppCfg() *config.Config
	// Log() *logrus.Entry
	// Trace(ctx context.Context, spanName string, attributes ...trace.SpanStartOption) (context.Context, trace.Span)
}

type Service interface{}
