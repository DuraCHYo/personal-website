package internal

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
)

const (
	serviceName     = "website"
	shutdownTimeout = 10 * time.Second
)

type stdoutErrorHandler struct {
	logger *slog.Logger
}

func (h stdoutErrorHandler) Handle(err error) {
	h.logger.Error("OpenTelemetry error", "error", err)
}

// SetupLogging configures the default slog logger to write JSON logs to stdout
// and, when the OTLP exporter can be created, also send them via OpenTelemetry.
// The returned function flushes and shuts down the OTel logger provider.
func SetupLogging(ctx context.Context) func() {
	stdoutHandler := slog.NewJSONHandler(os.Stdout, nil)
	slog.SetDefault(slog.New(stdoutHandler))

	exporterCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	exporter, err := otlploggrpc.New(exporterCtx, otlploggrpc.WithInsecure())
	if err != nil {
		slog.Error("Failed to create OTLP log exporter, logging to stdout only", "error", err)
		return func() {}
	}

	res, err := resource.New(ctx,
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
		resource.WithAttributes(semconv.ServiceName(serviceName)),
	)
	if err != nil {
		slog.Error("Failed to build OTel resource, logging to stdout only", "error", err)
		return func() {}
	}

	provider := log.NewLoggerProvider(
		log.WithResource(res),
		log.WithProcessor(log.NewBatchProcessor(exporter)),
	)
	otel.SetLoggerProvider(provider)
	otel.SetErrorHandler(stdoutErrorHandler{logger: slog.New(stdoutHandler)})

	otelHandler := otelslog.NewHandler(serviceName, otelslog.WithLoggerProvider(provider))
	slog.SetDefault(slog.New(fanoutHandler{handlers: []slog.Handler{stdoutHandler, otelHandler}}))

	return func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := provider.Shutdown(shutdownCtx); err != nil {
			slog.Error("Failed to shut down OTel logger provider", "error", err)
		}
	}
}

// fanoutHandler duplicates every record to all underlying handlers.
type fanoutHandler struct {
	handlers []slog.Handler
}

func (h fanoutHandler) Enabled(ctx context.Context, level slog.Level) bool {
	for _, handler := range h.handlers {
		if handler.Enabled(ctx, level) {
			return true
		}
	}
	return false
}

func (h fanoutHandler) Handle(ctx context.Context, record slog.Record) error {
	var errs []error
	for _, handler := range h.handlers {
		if !handler.Enabled(ctx, record.Level) {
			continue
		}
		if err := handler.Handle(ctx, record.Clone()); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (h fanoutHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}
	handlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		handlers[i] = handler.WithAttrs(attrs)
	}
	return fanoutHandler{handlers: handlers}
}

func (h fanoutHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	handlers := make([]slog.Handler, len(h.handlers))
	for i, handler := range h.handlers {
		handlers[i] = handler.WithGroup(name)
	}
	return fanoutHandler{handlers: handlers}
}
