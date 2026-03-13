package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	stdout "go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	serviceName = "my-awesome-service"
	env         = "production"
	version     = "v1.2.3"
)

type contextKey string

const routePatternKey contextKey = "route_pattern"

var (
	requestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "route", "status"},
	)

	requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "Duration of HTTP requests in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "route"},
	)
)

var logger *slog.Logger
var tracer trace.Tracer

// tracingHandler добавляет trace_id и span_id в записи лога, если они есть в контексте
type tracingHandler struct {
	inner slog.Handler
}

func (h *tracingHandler) Handle(ctx context.Context, r slog.Record) error {
	span := trace.SpanFromContext(ctx)
	if span.SpanContext().IsValid() {
		r.AddAttrs(
			slog.String("trace_id", span.SpanContext().TraceID().String()),
			slog.String("span_id", span.SpanContext().SpanID().String()),
		)
	}
	return h.inner.Handle(ctx, r)
}

func (h *tracingHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &tracingHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h *tracingHandler) WithGroup(name string) slog.Handler {
	return &tracingHandler{inner: h.inner.WithGroup(name)}
}

func (h *tracingHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.inner.Enabled(ctx, level)
}

func init() {
	// Базовый JSON-хендлер
	baseHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	// Оборачиваем в tracingHandler
	handler := &tracingHandler{inner: baseHandler}

	logger = slog.New(handler).With(
		slog.String("service", serviceName),
		slog.String("env", env),
		slog.String("version", version),
	)

	slog.SetDefault(logger)

	prometheus.MustRegister(requestsTotal)
	prometheus.MustRegister(requestDuration)

	initTracer()
}

func initTracer() {
	exporter, err := stdout.New(stdout.WithPrettyPrint())
	if err != nil {
		logger.Error("failed to create stdout exporter", "error", err)
		os.Exit(1)
	}

	res, err := resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion(version),
			attribute.String("environment", env),
		),
	)
	if err != nil {
		logger.Error("failed to create resource", "error", err)
		os.Exit(1)
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)

	tracer = otel.Tracer(serviceName)
}

func LogError(ctx context.Context, err error, msg string, args ...any) {
	if err == nil {
		return
	}
	args = append(args, slog.Any("error", err))
	logger.ErrorContext(ctx, msg, args...)
}

func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracer.Start(r.Context(), "HTTP "+r.Method+" "+GetRoutePattern(r))
		defer span.End()

		span.SetAttributes(
			attribute.String("http.method", r.Method),
			attribute.String("http.route", GetRoutePattern(r)),
			attribute.String("http.url", r.URL.String()),
		)

		start := time.Now()

		rw := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(rw, r.WithContext(ctx))

		method := r.Method
		route := GetRoutePattern(r)
		status := strconv.Itoa(rw.statusCode)

		requestsTotal.WithLabelValues(method, route, status).Inc()
		duration := time.Since(start).Seconds()
		requestDuration.WithLabelValues(method, route).Observe(duration)

		span.SetAttributes(attribute.Int("http.status_code", rw.statusCode))
	})
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello, world!"))
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("id")
	if userID == "" {
		userID = "unknown"
	}

	err := serviceOperation(r.Context(), userID)
	if err != nil {
		http.Error(w, "Internal error", http.StatusInternalServerError)
		return
	}

	w.Write([]byte("User info"))
}

func adminHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Admin area"))
}

func WithRoutePattern(ctx context.Context, pattern string) context.Context {
	return context.WithValue(ctx, routePatternKey, pattern)
}

func GetRoutePattern(r *http.Request) string {
	if pattern, ok := r.Context().Value(routePatternKey).(string); ok {
		return pattern
	}
	return r.URL.Path
}

func registerHandler(mux *http.ServeMux, pattern string, handler http.HandlerFunc) {
	mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
		ctx := WithRoutePattern(r.Context(), pattern)
		handler(w, r.WithContext(ctx))
	})
}

func serviceOperation(ctx context.Context, userID string) error {
	ctx, span := tracer.Start(ctx, "serviceOperation")
	defer span.End()

	span.SetAttributes(attribute.String("user.id", userID))
	// Пример логирования с trace_id из контекста
	slog.InfoContext(ctx, "service operation started", "userID", userID)

	time.Sleep(50 * time.Millisecond)

	if err := databaseQuery(ctx, userID); err != nil {
		span.RecordError(err)
		return err
	}
	return nil
}

func databaseQuery(ctx context.Context, userID string) error {
	_, span := tracer.Start(ctx, "databaseQuery")
	defer span.End()

	span.SetAttributes(attribute.String("db.system", "postgresql"))
	time.Sleep(20 * time.Millisecond)

	return nil
}

func main() {
	logger.InfoContext(context.Background(), "Сервис запущен", slog.Int("port", 8080))

	mux := http.NewServeMux()

	registerHandler(mux, "/", helloHandler)
	registerHandler(mux, "/user", userHandler)
	registerHandler(mux, "/admin", adminHandler)

	mux.Handle("/metrics", promhttp.Handler())

	handler := metricsMiddleware(mux)

	err := http.ListenAndServe(":8080", handler)
	if err != nil {
		LogError(context.Background(), err, "Сервер завершил работу с ошибкой")
		os.Exit(1)
	}
}
