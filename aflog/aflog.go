package aflog

import (
	"context"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func logger() *zap.Logger {
	if zlog != nil {
		return zlog
	}
	_ = New(Option{Env: "production", AppName: projectRootSegmentFromCwd()})
	if zlog != nil {
		return zlog
	}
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

func buildFields(ctx context.Context, kv ...KeyValue) []zapcore.Field {
	f := traceContext(ctx)
	for _, v := range contextKeyValues(ctx) {
		f = append(f, zap.Any(v.Key, v.Value))
	}
	for _, v := range kv {
		f = append(f, zap.Any(v.Key, v.Value))
	}
	return f
}

func Info(ctx context.Context, message string, kv ...KeyValue) {
	logger().Info(message, buildFields(ctx, kv...)...)
}

func Warn(ctx context.Context, message string, kv ...KeyValue) {
	logger().Warn(message, buildFields(ctx, kv...)...)
}

func Error(ctx context.Context, message string, kv ...KeyValue) {
	logger().Error(message, buildFields(ctx, kv...)...)
}

func Debug(ctx context.Context, message string, kv ...KeyValue) {
	logger().Debug(message, buildFields(ctx, kv...)...)
}

func DPanic(ctx context.Context, message string, kv ...KeyValue) {
	logger().DPanic(message, buildFields(ctx, kv...)...)
}

func Panic(ctx context.Context, message string, kv ...KeyValue) {
	logger().Panic(message, buildFields(ctx, kv...)...)
}

func Fatal(ctx context.Context, message string, kv ...KeyValue) {
	logger().Fatal(message, buildFields(ctx, kv...)...)
}
