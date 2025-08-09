package aflog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Option struct {
	Env     string
	AppName string
}
type LogContextKey string

const (
	LogContextKeyRequestID LogContextKey = "request_id"
)

type KeyValue struct {
	Key   string
	Value any
}

var zlog *zap.Logger

func New(opt Option) error {
	var zapCfg zap.Config
	if opt.Env == "local" {
		zapCfg = zap.NewDevelopmentConfig()
		zapCfg.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		zapCfg = zap.NewProductionConfig()
		zapCfg.EncoderConfig.MessageKey = "message"
		zapCfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	}
	zapCfg.EncoderConfig.FunctionKey = "func"
	zapCfg.EncoderConfig.CallerKey = "caller"
	segment := projectRootSegmentFromCwd()
	zapCfg.EncoderConfig.EncodeCaller = makeCallerEncoder(segment)
	var err error
	zlog, err = zapCfg.Build(zap.AddCaller(), zap.AddCallerSkip(1), zap.Fields(
		zap.String("service", opt.AppName), zap.String("environment", opt.Env),
	))
	return err
}

// projectRootSegmentFromCwd returns the current working directory's base name,
// which commonly corresponds to the project root folder (e.g., "afkit").
// On error, returns an empty string.
func projectRootSegmentFromCwd() string {
	cwd, err := os.Getwd()
	if err != nil {
		return ""
	}
	base := filepath.Base(cwd)
	if base == "." || base == string(filepath.Separator) {
		return ""
	}
	return base
}

// makeCallerEncoder builds a zapcore.CallerEncoder that trims the path to start
// from the provided segment (e.g., repo root name). If segment is empty or not
// found in the path, it falls back to the full path provided by zap.
func makeCallerEncoder(segment string) zapcore.CallerEncoder {
	return func(c zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
		file := strings.ReplaceAll(c.File, "\\", "/")
		if segment != "" {
			marker := "/" + segment + "/"
			if j := strings.Index(file, marker); j >= 0 {
				file = file[j+1:]
			}
		}
		enc.AppendString(fmt.Sprintf("%s:%d", file, c.Line))
	}
}
