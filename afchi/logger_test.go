package afchi_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arifirdaus3/afkit/afchi"
	"github.com/arifirdaus3/afkit/aflog"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func TestMain(m *testing.M) {
	_ = aflog.New(aflog.Option{Env: "production", AppName: "afchi-test"})
	m.Run()
}

func TestLogger_statusAndBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		writeStatus int
		body        string
		wantStatus  int
		wantBody    string
	}{
		{
			name:        "ok_with_body",
			writeStatus: http.StatusOK,
			body:        "hello",
			wantStatus:  http.StatusOK,
			wantBody:    "hello",
		},
		{
			name:        "not_found",
			writeStatus: http.StatusNotFound,
			body:        "missing",
			wantStatus:  http.StatusNotFound,
			wantBody:    "missing",
		},
		{
			name:        "internal_error",
			writeStatus: http.StatusInternalServerError,
			body:        "boom",
			wantStatus:  http.StatusInternalServerError,
			wantBody:    "boom",
		},
		{
			name:        "implicit_ok_no_WriteHeader",
			writeStatus: 0,
			body:        "plain",
			wantStatus:  http.StatusOK,
			wantBody:    "plain",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := afchi.Logger(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tt.writeStatus != 0 {
					w.WriteHeader(tt.writeStatus)
				}
				_, _ = io.WriteString(w, tt.body)
			}))

			req := httptest.NewRequest(http.MethodGet, "/items", nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status: got %d want %d", rec.Code, tt.wantStatus)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Fatalf("body: got %q want %q", got, tt.wantBody)
			}
		})
	}
}

func TestLogger_seedsChiStyleContext(t *testing.T) {
	t.Parallel()

	var (
		gotMethod     string
		gotPath       string
		gotReqID      string
		chiReqID      string
		gotLogEntry   middleware.LogEntry
		gotRequestURI string
		gotScheme     string
		gotHost       string
		gotProto      string
		gotRemoteIP   string
	)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(afchi.Logger)
	r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		gotMethod = req.Method
		gotPath = req.URL.Path
		chiReqID = middleware.GetReqID(req.Context())
		gotReqID, _ = req.Context().Value(aflog.LogContextKeyRequestID).(string)
		gotLogEntry = middleware.GetLogEntry(req)
		gotRequestURI = req.RequestURI
		gotScheme = "http"
		if req.TLS != nil {
			gotScheme = "https"
		}
		gotHost = req.Host
		gotProto = req.Proto
		gotRemoteIP = req.RemoteAddr
		w.WriteHeader(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/users/42?x=1", nil)
	req.Header.Set("X-Request-ID", "req-fixed-1")
	req.Host = "api.example.com"
	req.RemoteAddr = "203.0.113.10:54321"
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status: got %d want %d", rec.Code, http.StatusNoContent)
	}
	if gotMethod != http.MethodGet {
		t.Fatalf("method: got %q want %q", gotMethod, http.MethodGet)
	}
	if gotPath != "/users/42" {
		t.Fatalf("path: got %q want %q", gotPath, "/users/42")
	}
	if chiReqID != "req-fixed-1" {
		t.Fatalf("chi request id: got %q want %q", chiReqID, "req-fixed-1")
	}
	if gotReqID != "req-fixed-1" {
		t.Fatalf("aflog request id: got %q want %q", gotReqID, "req-fixed-1")
	}
	if gotLogEntry == nil {
		t.Fatal("expected chi LogEntry on request context")
	}
	if gotRequestURI != "/users/42?x=1" {
		t.Fatalf("request_uri: got %q want %q", gotRequestURI, "/users/42?x=1")
	}
	if gotScheme != "http" {
		t.Fatalf("scheme: got %q want %q", gotScheme, "http")
	}
	if gotHost != "api.example.com" {
		t.Fatalf("host: got %q want %q", gotHost, "api.example.com")
	}
	if gotProto != "HTTP/1.1" {
		t.Fatalf("proto: got %q want %q", gotProto, "HTTP/1.1")
	}
	if gotRemoteIP != "203.0.113.10:54321" {
		t.Fatalf("remote_ip: got %q want %q", gotRemoteIP, "203.0.113.10:54321")
	}
}

func TestLogger_missingRequestID(t *testing.T) {
	t.Parallel()

	var gotReqID any
	h := afchi.Logger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotReqID = r.Context().Value(aflog.LogContextKeyRequestID)
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/ping", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if gotReqID != nil {
		t.Fatalf("expected no request_id on context, got %#v", gotReqID)
	}
}

func TestLogger_recovererUsesLogEntry(t *testing.T) {
	t.Parallel()

	r := chi.NewRouter()
	r.Use(afchi.Logger)
	r.Use(middleware.Recoverer)
	r.Get("/panic", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status: got %d want %d", rec.Code, http.StatusInternalServerError)
	}
}

func TestLogger_jsonBodiesPassThrough(t *testing.T) {
	t.Parallel()

	payload := `{"name":"afkit"}`
	var gotReqBody string

	h := afchi.Logger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("ReadAll: %v", err)
		}
		gotReqBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"id":1}`)
	}))

	req := httptest.NewRequest(http.MethodPost, "/items?sort=name&sort=id", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer secret")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if gotReqBody != payload {
		t.Fatalf("handler body: got %q want %q", gotReqBody, payload)
	}
	if rec.Code != http.StatusCreated {
		t.Fatalf("status: got %d want %d", rec.Code, http.StatusCreated)
	}
	if got := rec.Body.String(); got != `{"id":1}` {
		t.Fatalf("response body: got %q", got)
	}
}

func TestLogger_nonJSONRequestBodyUntouched(t *testing.T) {
	t.Parallel()

	payload := "plain-text-body"
	var gotReqBody string

	h := afchi.Logger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("ReadAll: %v", err)
		}
		gotReqBody = string(b)
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "ok")
	}))

	req := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader(payload))
	req.Header.Set("Content-Type", "text/plain")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if gotReqBody != payload {
		t.Fatalf("handler body: got %q want %q", gotReqBody, payload)
	}
}

func TestLogger_largeJSONBodyStillReachesHandler(t *testing.T) {
	t.Parallel()

	payload := `{"data":"` + strings.Repeat("x", 4096) + `"}`
	var gotLen int

	h := afchi.Logger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("ReadAll: %v", err)
		}
		gotLen = len(b)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{}`)
	}))

	req := httptest.NewRequest(http.MethodPost, "/big", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if gotLen != len(payload) {
		t.Fatalf("handler body len: got %d want %d", gotLen, len(payload))
	}
}
