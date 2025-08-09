package aflog

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// helper to build a test logger with an observer and set it as the active zlog.
func withObservedLogger(t *testing.T, level zapcore.Level) (*observer.ObservedLogs, func()) {
	t.Helper()
	core, logs := observer.New(level)
	// AddCallerSkip(1) to mimic production setup so wrappers report correct caller
	zlog = zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	cleanup := func() { zlog = nil }
	return logs, cleanup
}

func findFieldValue(fields []zap.Field, key string) (interface{}, bool) {
	for _, f := range fields {
		if f.Key != key {
			continue
		}
		switch f.Type {
		case zapcore.StringType:
			return f.String, true
		case zapcore.Int64Type, zapcore.Int32Type, zapcore.Int16Type, zapcore.Int8Type:
			return f.Integer, true
		case zapcore.Uint64Type, zapcore.Uint32Type, zapcore.Uint16Type, zapcore.Uint8Type, zapcore.UintptrType:
			return f.Integer, true
		default:
			// For zap.Any(...) the value is carried in Interface
			if f.Interface != nil {
				return f.Interface, true
			}
		}
	}
	return nil, false
}

func TestLogger_NotNilWhenUninitialized(t *testing.T) {
	// Ensure global is nil then logger() initializes it
	zlog = nil
	l := logger()
	if l == nil {
		t.Fatalf("expected non-nil logger from logger()")
	}
}

func TestInfo_WithContextAndKeyValues(t *testing.T) {
	logs, done := withObservedLogger(t, zapcore.DebugLevel)
	defer done()

	ctx := context.WithValue(context.Background(), LogContextKeyRequestID, "rid-123")
	Info(ctx, "hello", KeyValue{Key: "k1", Value: 123}, KeyValue{Key: "k2", Value: "v2"})

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}
	e := entries[0]
	if e.Level != zapcore.InfoLevel {
		t.Fatalf("expected info level, got %v", e.Level)
	}
	if e.Message != "hello" {
		t.Fatalf("unexpected message: %q", e.Message)
	}

	if v, ok := findFieldValue(e.Context, "request_id"); !ok || !reflect.DeepEqual(v, "rid-123") {
		t.Fatalf("missing or wrong request_id field, got: %#v", v)
	}
	if v, ok := findFieldValue(e.Context, "k1"); !ok || !reflect.DeepEqual(v, 123) {
		switch n := v.(type) {
		case int64:
			if n != 123 {
				t.Fatalf("wrong k1 numeric value, got: %v", n)
			}
		case int:
			if n != 123 {
				t.Fatalf("wrong k1 numeric value, got: %v", n)
			}
		default:
			t.Fatalf("missing or wrong k1 field, got: %#v (type %T)", v, v)
		}
	}
	if v, ok := findFieldValue(e.Context, "k2"); !ok || !reflect.DeepEqual(v, "v2") {
		t.Fatalf("missing or wrong k2 field, got: %#v", v)
	}
}

func TestLevels_DebugInfoWarnError(t *testing.T) {
	logs, done := withObservedLogger(t, zapcore.DebugLevel)
	defer done()

	ctx := context.Background()
	Debug(ctx, "d")
	Info(ctx, "i")
	Warn(ctx, "w")
	Error(ctx, "e")

	entries := logs.All()
	if len(entries) != 4 {
		t.Fatalf("expected 4 entries, got %d", len(entries))
	}
	expected := []zapcore.Level{zapcore.DebugLevel, zapcore.InfoLevel, zapcore.WarnLevel, zapcore.ErrorLevel}
	for i, lv := range expected {
		if entries[i].Level != lv {
			t.Fatalf("entry %d: expected level %v, got %v", i, lv, entries[i].Level)
		}
	}
}

func TestPanic_LogsAndPanics(t *testing.T) {
	logs, done := withObservedLogger(t, zapcore.DebugLevel)
	defer done()

	defer func() {
		if r := recover(); r == nil {
			t.Fatalf("expected panic but none occurred")
		}
		// ensure a panic-level entry was logged
		entries := logs.All()
		if len(entries) == 0 {
			t.Fatalf("no log entries captured")
		}
		last := entries[len(entries)-1]
		if last.Level != zapcore.PanicLevel {
			t.Fatalf("expected last entry at PanicLevel, got %v", last.Level)
		}
		if last.Message != "boom" {
			t.Fatalf("unexpected panic message: %q", last.Message)
		}
	}()

	Panic(context.Background(), "boom")
}

func TestDPanic_UsesLoggerBehavior(t *testing.T) {
	// Here we just ensure DPanic logs at DPanicLevel when using an observed logger.
	logs, done := withObservedLogger(t, zapcore.DebugLevel)
	defer done()

	// DPanic on a non-development logger shouldn't panic; our observed logger isn't configured with Development flag.
	DPanic(context.Background(), "check")
	entries := logs.All()
	if len(entries) != 1 || entries[0].Level != zapcore.DPanicLevel {
		t.Fatalf("expected one DPanic entry, got: %+v", entries)
	}
}

func TestProjectRootSegmentFromCwd(t *testing.T) {
	old, _ := os.Getwd()
	defer func() { _ = os.Chdir(old) }()

	tmp := t.TempDir()
	// create a nested folder to ensure we pick the base
	nested := filepath.Join(tmp, "afkit-test-root")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatalf("mkdir temp: %v", err)
	}
	if err := os.Chdir(nested); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	got := projectRootSegmentFromCwd()
	if got != "afkit-test-root" {
		t.Fatalf("expected 'afkit-test-root', got %q", got)
	}
}

func TestMakeCallerEncoder_TrimsFromSegment(t *testing.T) {
	enc := makeCallerEncoder("afkit")
	// simulate a windows-style path which should be normalized internally
	file := `C:\Project\Go\lion-parcel\afkit\aflog\init.go`
	c := zapcore.NewEntryCaller(0, file, 42, true)

	// capture what the encoder appends using a minimal PrimitiveArrayEncoder
	pae := &primitiveArrayCollector{}
	enc(c, pae)
	if len(pae.items) != 1 {
		t.Fatalf("expected 1 encoded item, got %d", len(pae.items))
	}
	got := pae.items[0]
	want := "afkit/aflog/init.go:42"
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// primitiveArrayCollector implements zapcore.PrimitiveArrayEncoder for test capture.
type primitiveArrayCollector struct{ items []string }

func (p *primitiveArrayCollector) AppendBool(bool)                    { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendByteString(v []byte)          { p.items = append(p.items, string(v)) }
func (p *primitiveArrayCollector) AppendComplex128(complex128)        { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendComplex64(complex64)          { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendDuration(time.Duration)       { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendFloat64(float64)              { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendFloat32(float32)              { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendInt(int)                      { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendInt64(int64)                  { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendInt32(int32)                  { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendInt16(int16)                  { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendInt8(int8)                    { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendString(v string)              { p.items = append(p.items, v) }
func (p *primitiveArrayCollector) AppendTime(time.Time)               { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendUint(uint)                    { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendUint64(uint64)                { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendUint32(uint32)                { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendUint16(uint16)                { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendUint8(uint8)                  { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendUintptr(uintptr)              { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendReflected(interface{})        { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendArray(zapcore.ArrayMarshaler) { p.items = append(p.items, "") }
func (p *primitiveArrayCollector) AppendObject(zapcore.ObjectMarshaler) {
	p.items = append(p.items, "")
}
