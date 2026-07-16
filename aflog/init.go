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
	Level   string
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
	if opt.Level != "" {
		lvl, err := zap.ParseAtomicLevel(opt.Level)
		if err != nil {
			return fmt.Errorf("aflog: level %q: %w", opt.Level, err)
		}
		zapCfg.Level = lvl
	}
	zapCfg.EncoderConfig.FunctionKey = "func"
	zapCfg.EncoderConfig.CallerKey = "caller"
	zapCfg.EncoderConfig.EncodeCaller = zapcore.ShortCallerEncoder
	var err error
	zlog, err = zapCfg.Build(
		zap.AddCaller(),
		zap.AddCallerSkip(1),
		zap.WrapCore(func(core zapcore.Core) zapcore.Core {
			return &shortFuncCore{Core: core}
		}),
		zap.Fields(
			zap.String("service", opt.AppName), zap.String("environment", opt.Env),
		),
	)
	return err
}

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

func shortFunction(name string) string {
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		return name[i+1:]
	}
	return name
}

type shortFuncCore struct {
	zapcore.Core
}

func (c *shortFuncCore) With(fields []zapcore.Field) zapcore.Core {
	return &shortFuncCore{Core: c.Core.With(fields)}
}

func (c *shortFuncCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if c.Enabled(ent.Level) {
		return ce.AddCore(ent, c)
	}
	return ce
}

func (c *shortFuncCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	if ent.Caller.Defined {
		ent.Caller.Function = shortFunction(ent.Caller.Function)
	}
	return c.Core.Write(ent, fields)
}
