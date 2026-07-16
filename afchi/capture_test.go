package afchi

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestLimitedBuffer_trimsAtLimit(t *testing.T) {
	t.Parallel()

	b := newLimitedBuffer(8)
	n, err := b.Write([]byte("abcdefghij"))
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if n != 10 {
		t.Fatalf("Write n: got %d want 10", n)
	}
	got := b.loggedString()
	want := "abcdefgh... [trimmed]"
	if got != want {
		t.Fatalf("loggedString: got %q want %q", got, want)
	}
}

func TestLimitedBuffer_keepsShortBody(t *testing.T) {
	t.Parallel()

	b := newLimitedBuffer(32)
	_, _ = b.Write([]byte(`{"ok":true}`))
	if got := b.loggedString(); got != `{"ok":true}` {
		t.Fatalf("loggedString: got %q", got)
	}
}

func TestIsJSONContentType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		ct   string
		want bool
	}{
		{ct: "application/json", want: true},
		{ct: "application/json; charset=utf-8", want: true},
		{ct: "APPLICATION/JSON", want: true},
		{ct: "text/plain", want: false},
		{ct: "application/jsonx", want: false},
		{ct: "", want: false},
	}

	for _, tt := range tests {
		name := tt.ct
		if name == "" {
			name = "empty"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := isJSONContentType(tt.ct); got != tt.want {
				t.Fatalf("isJSONContentType(%q): got %v want %v", tt.ct, got, tt.want)
			}
		})
	}
}

func TestHeaderFields_redactsSensitive(t *testing.T) {
	t.Parallel()

	h := http.Header{}
	h.Set("Content-Type", "application/json")
	h.Set("Authorization", "Bearer secret")
	h.Set("Cookie", "session=abc")
	h.Add("X-Custom", "one")
	h.Add("X-Custom", "two")

	got := headerFields(h)
	if got["Content-Type"] != "application/json" {
		t.Fatalf("Content-Type: got %q", got["Content-Type"])
	}
	if got["Authorization"] != redactedValue {
		t.Fatalf("Authorization: got %q", got["Authorization"])
	}
	if got["Cookie"] != redactedValue {
		t.Fatalf("Cookie: got %q", got["Cookie"])
	}
	if got["X-Custom"] != "one, two" {
		t.Fatalf("X-Custom: got %q", got["X-Custom"])
	}
}

func TestQueryFields(t *testing.T) {
	t.Parallel()

	q := url.Values{"q": {"go"}, "tag": {"a", "b"}}
	got := queryFields(q)
	if got["q"][0] != "go" {
		t.Fatalf("q: got %#v", got["q"])
	}
	if strings.Join(got["tag"], ",") != "a,b" {
		t.Fatalf("tag: got %#v", got["tag"])
	}
	got["tag"][0] = "mutated"
	if q.Get("tag") != "a" {
		t.Fatal("queryFields must copy values")
	}
}

func TestIsRedactedHeader(t *testing.T) {
	t.Parallel()

	tests := []struct {
		key  string
		want bool
	}{
		{key: "Authorization", want: true},
		{key: "authorization", want: true},
		{key: "Content-Type", want: false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s_%v", tt.key, tt.want), func(t *testing.T) {
			t.Parallel()
			if got := isRedactedHeader(tt.key); got != tt.want {
				t.Fatalf("isRedactedHeader(%q): got %v want %v", tt.key, got, tt.want)
			}
		})
	}
}
