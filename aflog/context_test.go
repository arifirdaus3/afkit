package aflog

import (
	"context"
	"reflect"
	"sync"
	"testing"

	"go.uber.org/zap/zapcore"
)

func TestWith_AccumulatesAcrossLayers_LoggedOnce(t *testing.T) {
	logs, done := withObservedLogger(t, zapcore.DebugLevel)
	defer done()

	ctx := With(context.Background(), KeyValue{Key: "layer", Value: "delivery"})
	ctx = With(ctx, KeyValue{Key: "usecase", Value: "create_order"})
	_ = With(ctx, KeyValue{Key: "repo", Value: "orders"}, KeyValue{Key: "rows", Value: 1})

	Info(ctx, "request completed")

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}
	e := entries[0]
	if e.Message != "request completed" {
		t.Fatalf("unexpected message: %q", e.Message)
	}

	cases := []struct {
		key  string
		want any
	}{
		{"layer", "delivery"},
		{"usecase", "create_order"},
		{"repo", "orders"},
		{"rows", 1},
	}
	for _, tc := range cases {
		t.Run(tc.key, func(t *testing.T) {
			assertField(t, e.Context, tc.key, tc.want)
		})
	}
}

func TestWith_scenarios(t *testing.T) {
	cases := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "child_context_shares_bag_with_parent",
			run: func(t *testing.T) {
				logs, done := withObservedLogger(t, zapcore.DebugLevel)
				defer done()

				parent := With(context.Background(), KeyValue{Key: "request_id", Value: "rid-1"})
				child, cancel := context.WithCancel(parent)
				defer cancel()
				_ = With(child, KeyValue{Key: "user_id", Value: "u-9"})

				Info(parent, "done")
				entries := logs.All()
				if len(entries) != 1 {
					t.Fatalf("expected 1 log entry, got %d", len(entries))
				}
				assertField(t, entries[0].Context, "request_id", "rid-1")
				assertField(t, entries[0].Context, "user_id", "u-9")
			},
		},
		{
			name: "duplicate_keys_last_wins",
			run: func(t *testing.T) {
				logs, done := withObservedLogger(t, zapcore.DebugLevel)
				defer done()

				ctx := With(context.Background(), KeyValue{Key: "status", Value: "started"})
				_ = With(ctx, KeyValue{Key: "status", Value: "ok"})
				Info(ctx, "done")

				entries := logs.All()
				if len(entries) != 1 {
					t.Fatalf("expected 1 log entry, got %d", len(entries))
				}
				var statusCount int
				for _, f := range entries[0].Context {
					if f.Key != "status" {
						continue
					}
					statusCount++
					got := f.Interface
					if f.String != "" {
						got = f.String
					}
					if got != "ok" {
						t.Fatalf("expected status=ok, got %#v", got)
					}
				}
				if statusCount != 1 {
					t.Fatalf("expected one status field, got %d", statusCount)
				}
			},
		},
		{
			name: "empty_with_seeds_bag",
			run: func(t *testing.T) {
				logs, done := withObservedLogger(t, zapcore.DebugLevel)
				defer done()

				ctx := With(context.Background())
				_ = With(ctx, KeyValue{Key: "from", Value: "repo"})
				Info(ctx, "edge")

				entries := logs.All()
				if len(entries) != 1 {
					t.Fatalf("expected 1 log entry, got %d", len(entries))
				}
				assertField(t, entries[0].Context, "from", "repo")
			},
		},
		{
			name: "nil_context",
			run: func(t *testing.T) {
				logs, done := withObservedLogger(t, zapcore.DebugLevel)
				defer done()

				ctx := With(nil, KeyValue{Key: "k", Value: "v"})
				Info(ctx, "ok")

				entries := logs.All()
				if len(entries) != 1 {
					t.Fatalf("expected 1 log entry, got %d", len(entries))
				}
				assertField(t, entries[0].Context, "k", "v")
			},
		},
		{
			name: "call_site_kv_appends_after_context",
			run: func(t *testing.T) {
				logs, done := withObservedLogger(t, zapcore.DebugLevel)
				defer done()

				ctx := With(context.Background(), KeyValue{Key: "status", Value: "ctx"})
				Info(ctx, "done", KeyValue{Key: "status", Value: "call"})

				entries := logs.All()
				if len(entries) != 1 {
					t.Fatalf("expected 1 log entry, got %d", len(entries))
				}
				var values []any
				for _, f := range entries[0].Context {
					if f.Key != "status" {
						continue
					}
					if f.String != "" {
						values = append(values, f.String)
						continue
					}
					values = append(values, f.Interface)
				}
				if len(values) < 2 {
					t.Fatalf("expected both context and call-site status fields, got %#v", values)
				}
				if values[len(values)-1] != "call" {
					t.Fatalf("expected last status=call, got %#v", values)
				}
			},
		},
		{
			name: "unseeded_parent_misses_child_bag",
			run: func(t *testing.T) {
				logs, done := withObservedLogger(t, zapcore.DebugLevel)
				defer done()

				parent := context.Background()
				child := With(parent, KeyValue{Key: "from", Value: "usecase"})
				Info(parent, "edge")
				Info(child, "inner")

				entries := logs.All()
				if len(entries) != 2 {
					t.Fatalf("expected 2 log entries, got %d", len(entries))
				}
				if _, ok := findFieldValue(entries[0].Context, "from"); ok {
					t.Fatalf("unseeded parent should not see child fields")
				}
				assertField(t, entries[1].Context, "from", "usecase")
			},
		},
		{
			name: "works_without_with",
			run: func(t *testing.T) {
				logs, done := withObservedLogger(t, zapcore.DebugLevel)
				defer done()

				Info(context.Background(), "plain", KeyValue{Key: "k", Value: "v"})
				entries := logs.All()
				if len(entries) != 1 {
					t.Fatalf("expected 1 log entry, got %d", len(entries))
				}
				assertField(t, entries[0].Context, "k", "v")
			},
		},
		{
			name: "request_id_context_value_still_emitted",
			run: func(t *testing.T) {
				logs, done := withObservedLogger(t, zapcore.DebugLevel)
				defer done()

				ctx := context.WithValue(context.Background(), LogContextKeyRequestID, "rid-legacy")
				ctx = With(ctx, KeyValue{Key: "usecase", Value: "pay"})
				Info(ctx, "done")

				entries := logs.All()
				if len(entries) != 1 {
					t.Fatalf("expected 1 log entry, got %d", len(entries))
				}
				assertField(t, entries[0].Context, "request_id", "rid-legacy")
				assertField(t, entries[0].Context, "usecase", "pay")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestWith_ConcurrentEnrichment(t *testing.T) {
	logs, done := withObservedLogger(t, zapcore.DebugLevel)
	defer done()

	ctx := With(context.Background())
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_ = With(ctx, KeyValue{Key: "n", Value: i})
		}(i)
	}
	wg.Wait()

	Info(ctx, "done")
	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}
	if _, ok := findFieldValue(entries[0].Context, "n"); !ok {
		t.Fatalf("expected field n after concurrent With")
	}
}

func TestContextKeyValues_NilAndEmpty(t *testing.T) {
	cases := []struct {
		name string
		ctx  context.Context
		want int
	}{
		{"nil_context", nil, 0},
		{"background", context.Background(), 0},
		{"seeded_empty", With(context.Background()), 0},
		{"with_fields", With(context.Background(), KeyValue{Key: "a", Value: 1}, KeyValue{Key: "b", Value: 2}), 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := contextKeyValues(tc.ctx)
			if len(got) != tc.want {
				t.Fatalf("len=%d, want %d", len(got), tc.want)
			}
		})
	}
}

func assertField(t *testing.T, fields []zapcore.Field, key string, want any) {
	t.Helper()
	v, ok := findFieldValue(fields, key)
	if !ok {
		t.Fatalf("missing field %q", key)
	}
	if reflect.DeepEqual(v, want) {
		return
	}
	if n, ok := v.(int64); ok {
		if w, ok := want.(int); ok && n == int64(w) {
			return
		}
	}
	t.Fatalf("field %q: got %#v, want %#v", key, v, want)
}
