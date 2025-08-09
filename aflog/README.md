# aflog

Minimal, context-aware logging for Go built on Uber's zap. It provides:

- Simple helpers: Debug, Info, Warn, Error, DPanic, Panic, Fatal
- Structured fields via KeyValue (uses zap.Any under the hood)
- Automatic request_id propagation from context
- Sensible defaults with tiny setup: local vs production modes
- Clean caller paths trimmed to start at your repo root segment (e.g., afkit/aflog/init.go:42)

## Quick start

Initialize once at startup (recommended):

```
ctx := context.Background()
_ = aflog.New(aflog.Option{Env: "local", AppName: "my-service"})

aflog.Info(ctx, "service started", aflog.KeyValue{Key: "port", Value: 8080})
```

If you forget to initialize, the package will auto-initialize to production defaults on first use, and fall back to a no-op logger as a last resort.

### Context propagation (request_id)

If the context contains a request ID under key `aflog.LogContextKeyRequestID`, it will be included automatically as `request_id` in log entries.

```
ctx := context.WithValue(context.Background(), aflog.LogContextKeyRequestID, "req-123")
aflog.Error(ctx, "db query failed", aflog.KeyValue{Key: "err", Value: err})
```

## API overview

- Initialization
  - `func New(opt Option) error`
  - `type Option struct { Env string; AppName string }`
    - Env: "local" uses zap development config with colored levels; any other value uses production config with ISO8601 times and `message` field.
    - AppName: emitted as `service` field.

- Logging helpers (all accept `context.Context`, message string, and optional `KeyValue` fields):
  - `Debug`, `Info`, `Warn`, `Error`, `DPanic`, `Panic`, `Fatal`

- Types
  - `type KeyValue struct { Key string; Value any }`
  - `type LogContextKey string`
  - `const LogContextKeyRequestID LogContextKey = "request_id"`

## Output format and fields

- Common fields added automatically:
  - `service` (from Option.AppName), `environment` (from Option.Env)
  - `caller` (trimmed to start at your repo root segment, e.g., `afkit/aflog/init.go:42`)
  - `func` (function name)
  - `request_id` when present in context
- Production mode uses ISO8601 timestamps and a `message` key; local mode uses zap's development encoder with colored levels.

## Tips

- Call `aflog.New(...)` once during program startup. Re-initializing swaps the global logger for subsequent calls.
- Fields use `zap.Any` internally, so you can pass any Go value in `KeyValue.Value`.
- Log level comes from zap configs: development config is more verbose; production config is conservative.

## Example: HTTP middleware

```
func withRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" { reqID = uuid.NewString() }
		ctx := context.WithValue(r.Context(), aflog.LogContextKeyRequestID, reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
```

## License

Same license as the repository root.
