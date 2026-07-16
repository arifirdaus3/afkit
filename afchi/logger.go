package afchi

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/arifirdaus3/afkit/aflog"
	"github.com/go-chi/chi/v5/middleware"
)

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := seedContext(r)
		r = r.WithContext(ctx)

		var reqBody *limitedBuffer
		if r.Body != nil && isJSONContentType(r.Header.Get("Content-Type")) {
			reqBody = newLimitedBuffer(bodyLimit)
			r.Body = io.NopCloser(io.TeeReader(r.Body, reqBody))
		}

		respBody := newLimitedBuffer(bodyLimit)
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		ww.Tee(respBody)

		entry := &logEntry{
			ctx:      ctx,
			reqBody:  reqBody,
			respBody: respBody,
		}

		t1 := time.Now()
		defer func() {
			if reqBody != nil {
				_, _ = io.Copy(io.Discard, r.Body)
			}
			entry.Write(ww.Status(), ww.BytesWritten(), ww.Header(), time.Since(t1), nil)
		}()

		next.ServeHTTP(ww, middleware.WithLogEntry(r, entry))
	})
}

type logEntry struct {
	ctx      context.Context
	reqBody  *limitedBuffer
	respBody *limitedBuffer
}

func (e *logEntry) Write(status, bytes int, header http.Header, elapsed time.Duration, _ any) {
	if status == 0 {
		status = http.StatusOK
	}

	kv := []aflog.KeyValue{
		{Key: "status", Value: status},
		{Key: "bytes", Value: bytes},
		{Key: "duration_ms", Value: elapsed.Milliseconds()},
	}

	if respHeaders := headerFields(header); len(respHeaders) > 0 {
		kv = append(kv, aflog.KeyValue{Key: "response_headers", Value: respHeaders})
	}
	if body := e.reqBody.loggedString(); body != "" {
		kv = append(kv, aflog.KeyValue{Key: "request_body", Value: body})
	}
	if isJSONContentType(header.Get("Content-Type")) {
		if body := e.respBody.loggedString(); body != "" {
			kv = append(kv, aflog.KeyValue{Key: "response_body", Value: body})
		}
	}

	ctx := aflog.With(e.ctx, kv...)
	logByStatus(ctx, status, "request completed")
}

func (e *logEntry) Panic(v any, stack []byte) {
	aflog.Error(e.ctx, "request panic",
		aflog.KeyValue{Key: "panic", Value: fmt.Sprint(v)},
		aflog.KeyValue{Key: "stack", Value: string(stack)},
	)
}

func seedContext(r *http.Request) context.Context {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}

	remoteIP := middleware.GetClientIP(r.Context())
	if remoteIP == "" {
		remoteIP = r.RemoteAddr
	}

	kv := []aflog.KeyValue{
		{Key: "method", Value: r.Method},
		{Key: "path", Value: r.URL.Path},
		{Key: "request_uri", Value: r.RequestURI},
		{Key: "scheme", Value: scheme},
		{Key: "host", Value: r.Host},
		{Key: "proto", Value: r.Proto},
		{Key: "remote_ip", Value: remoteIP},
	}
	if query := queryFields(r.URL.Query()); len(query) > 0 {
		kv = append(kv, aflog.KeyValue{Key: "query", Value: query})
	}
	if reqHeaders := headerFields(r.Header); len(reqHeaders) > 0 {
		kv = append(kv, aflog.KeyValue{Key: "request_headers", Value: reqHeaders})
	}

	ctx := aflog.With(r.Context(), kv...)

	reqID := middleware.GetReqID(r.Context())
	if reqID == "" {
		return ctx
	}

	ctx = context.WithValue(ctx, aflog.LogContextKeyRequestID, reqID)
	return aflog.With(ctx, aflog.KeyValue{Key: "request_id", Value: reqID})
}

func logByStatus(ctx context.Context, status int, msg string) {
	switch {
	case status >= http.StatusInternalServerError:
		aflog.Error(ctx, msg)
	case status >= http.StatusBadRequest:
		aflog.Warn(ctx, msg)
	default:
		aflog.Info(ctx, msg)
	}
}
