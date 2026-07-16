# aflog

Minimal, context-aware logging for Go built on Uber's zap. It provides:

- Simple helpers: Debug, Info, Warn, Error, DPanic, Panic, Fatal
- Structured fields via KeyValue (uses zap.Any under the hood)
- Accumulated request fields via `With` (enrich in usecase/repo, log once at the edge)
- Automatic request_id propagation from context
- Sensible defaults with tiny setup: local vs production modes
- Clean caller paths as package/file:line (e.g., aflog/init.go:42) and short func names (e.g., usecase.(*T).Method)

## Quick start

Initialize once at startup (recommended):

```go
ctx := context.Background()
_ = aflog.New(aflog.Option{
	Env:     "local",
	AppName: "my-service",
	Level:   "debug", // optional: debug|info|warn|error (empty keeps env default)
})

aflog.Info(ctx, "service started", aflog.KeyValue{Key: "port", Value: 8080})
```

If you forget to initialize, the package will auto-initialize to production defaults on first use, and fall back to a no-op logger as a last resort.

### Contextual fields (`With`)

Seed a field bag on the request context in middleware/delivery. Deeper layers call `With` to add fields. Log once at the edge; the entry includes every field collected along the way.

```go
// delivery / middleware — seed once, log once
ctx := aflog.With(r.Context(),
	aflog.KeyValue{Key: "method", Value: r.Method},
	aflog.KeyValue{Key: "path", Value: r.URL.Path},
)
err := usecase.CreateOrder(ctx, in)
if err != nil {
	aflog.Error(ctx, "request failed", aflog.KeyValue{Key: "err", Value: err})
	return
}
aflog.Info(ctx, "request completed")

// usecase — enrich only
ctx = aflog.With(ctx, aflog.KeyValue{Key: "user_id", Value: userID})

// repository — enrich only (return value optional once the bag exists)
_ = aflog.With(ctx, aflog.KeyValue{Key: "table", Value: "orders"})
```

Rules:

- Call `With` in middleware before handing `ctx` down so usecase and repository write into the same bag.
- Child contexts (`WithCancel`, `WithTimeout`, …) share that bag after you seed the parent.
- Duplicate keys are last-wins inside the bag.
- Call-site `KeyValue`s on `Info`/`Error`/… append after context fields.

`With(ctx)` with no fields only seeds an empty bag.

### Context propagation (request_id)

If the context contains a request ID under key `aflog.LogContextKeyRequestID`, it will be included automatically as `request_id` in log entries.

```go
ctx := context.WithValue(context.Background(), aflog.LogContextKeyRequestID, "req-123")
aflog.Error(ctx, "db query failed", aflog.KeyValue{Key: "err", Value: err})
```

You can also put `request_id` in the bag with `With` instead of `context.WithValue`.

## API overview

- Initialization
  - `func New(opt Option) error`
  - `type Option struct { Env string; AppName string; Level string }`
    - Env: "local" uses zap development config with colored levels; any other value uses production config with ISO8601 times and `message` field.
    - AppName: emitted as `service` field.
    - Level: minimum level (`debug`, `info`, `warn`, `error`, …). Empty keeps the env default (debug for local, info for production). Invalid values make `New` return an error.

- Context fields
  - `func With(ctx context.Context, kv ...KeyValue) context.Context`

- Logging helpers (all accept `context.Context`, message string, and optional `KeyValue` fields):
  - `Debug`, `Info`, `Warn`, `Error`, `DPanic`, `Panic`, `Fatal`

- Types
  - `type KeyValue struct { Key string; Value any }`
  - `type LogContextKey string`
  - `const LogContextKeyRequestID LogContextKey = "request_id"`

## Output format and fields

- Common fields added automatically:
  - `service` (from Option.AppName), `environment` (from Option.Env)
  - `caller` (package/file:line, e.g., `aflog/init.go:42`)
  - `func` (short function name, e.g., `usecase.(*scrapeSaver).saveDB`)
  - `request_id` when present via `LogContextKeyRequestID`
  - any fields stored with `With`
- Production mode uses ISO8601 timestamps and a `message` key; local mode uses zap's development encoder with colored levels.

## Tips

- Call `aflog.New(...)` once during program startup. Re-initializing swaps the global logger for subsequent calls.
- Fields use `zap.Any` internally, so you can pass any Go value in `KeyValue.Value`.
- Set `Option.Level` from config/env (e.g. `os.Getenv("LOG_LEVEL")`) when you need an explicit minimum level.

## Example: HTTP middleware

```go
func withRequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get("X-Request-ID")
		if reqID == "" {
			reqID = uuid.NewString()
		}
		ctx := aflog.With(r.Context(),
			aflog.KeyValue{Key: "request_id", Value: reqID},
			aflog.KeyValue{Key: "method", Value: r.Method},
			aflog.KeyValue{Key: "path", Value: r.URL.Path},
		)
		next.ServeHTTP(w, r.WithContext(ctx))
		aflog.Info(ctx, "request completed")
	})
}
```

## License

Same license as the repository root.
