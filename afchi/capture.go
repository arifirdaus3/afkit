package afchi

import (
	"bytes"
	"net/http"
	"net/url"
	"strings"
)

const (
	bodyLimit     = 1024
	redactedValue = "[redacted]"
)

func isRedactedHeader(key string) bool {
	switch http.CanonicalHeaderKey(key) {
	case "Authorization", "Proxy-Authorization", "Cookie", "Set-Cookie", "X-Api-Key", "X-Auth-Token":
		return true
	default:
		return false
	}
}

type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func newLimitedBuffer(limit int) *limitedBuffer {
	return &limitedBuffer{limit: limit}
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.limit <= 0 {
		return len(p), nil
	}
	remain := b.limit - b.buf.Len()
	switch {
	case remain <= 0:
		if len(p) > 0 {
			b.truncated = true
		}
	case len(p) > remain:
		_, _ = b.buf.Write(p[:remain])
		b.truncated = true
	default:
		_, _ = b.buf.Write(p)
	}
	return len(p), nil
}

func (b *limitedBuffer) loggedString() string {
	if b == nil || b.buf.Len() == 0 {
		return ""
	}
	s := b.buf.String()
	if b.truncated {
		return s + "... [trimmed]"
	}
	return s
}

func isJSONContentType(contentType string) bool {
	mediaType, _, _ := strings.Cut(contentType, ";")
	return strings.EqualFold(strings.TrimSpace(mediaType), "application/json")
}

func headerFields(h http.Header) map[string]string {
	if len(h) == 0 {
		return nil
	}
	out := make(map[string]string, len(h))
	for key, values := range h {
		if isRedactedHeader(key) {
			out[key] = redactedValue
			continue
		}
		out[key] = strings.Join(values, ", ")
	}
	return out
}

func queryFields(q url.Values) map[string][]string {
	if len(q) == 0 {
		return nil
	}
	out := make(map[string][]string, len(q))
	for key, values := range q {
		copied := make([]string, len(values))
		copy(copied, values)
		out[key] = copied
	}
	return out
}
