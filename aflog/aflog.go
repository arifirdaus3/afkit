package aflog

import (
	"context"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// logger returns the active logger or initializes one with defaults when uninitialized.
func logger() *zap.Logger {
	if zlog != nil {
		return zlog
	}
	// Initialize via New() with sensible defaults instead of using zap.NewDevelopment directly.
	// Env defaults to "production" and AppName is inferred from the repo root segment if possible.
	_ = New(Option{Env: "production", AppName: projectRootSegmentFromCwd()})
	if zlog != nil {
		return zlog
	}
	// As a last resort, return a no-op logger to avoid panics.
	return zap.NewNop()
}
func traceContext(ctx context.Context) []zapcore.Field {
	fields := []zapcore.Field{}
	requestID, ok := ctx.Value(LogContextKeyRequestID).(string)
	if ok && requestID != "" {
		fields = append(fields, zap.String("request_id", requestID))
	}

	return fields
}

// buildFields combines context fields and KeyValue parameters into a single slice of zapcore.Field.
func buildFields(ctx context.Context, kv ...KeyValue) []zapcore.Field {
	f := traceContext(ctx)
	for _, v := range kv {
		f = append(f, zap.Any(v.Key, v.Value))
	}
	return f
}

// Info logs a message at InfoLevel.
func Info(ctx context.Context, message string, kv ...KeyValue) {
	logger().Info(message, buildFields(ctx, kv...)...)
}

// Warn logs a message at WarnLevel.
func Warn(ctx context.Context, message string, kv ...KeyValue) {
	logger().Warn(message, buildFields(ctx, kv...)...)
}

// Error logs a message at ErrorLevel.
func Error(ctx context.Context, message string, kv ...KeyValue) {
	logger().Error(message, buildFields(ctx, kv...)...)
}

// Debug logs a message at DebugLevel.
func Debug(ctx context.Context, message string, kv ...KeyValue) {
	logger().Debug(message, buildFields(ctx, kv...)...)
}

// DPanic logs a message at DPanicLevel. In development, the logger then panics.
func DPanic(ctx context.Context, message string, kv ...KeyValue) {
	logger().DPanic(message, buildFields(ctx, kv...)...)
}

// Panic logs a message at PanicLevel and then panics.
func Panic(ctx context.Context, message string, kv ...KeyValue) {
	logger().Panic(message, buildFields(ctx, kv...)...)
}

// Fatal logs a message at FatalLevel and then calls os.Exit(1).
func Fatal(ctx context.Context, message string, kv ...KeyValue) {
	logger().Fatal(message, buildFields(ctx, kv...)...)
}
