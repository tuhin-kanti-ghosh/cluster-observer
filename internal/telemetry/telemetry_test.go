package telemetry

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestNewDefaults(t *testing.T) {
	c := New("http://localhost:9090")
	if c.BaseURL != "http://localhost:9090" {
		t.Fatalf("BaseURL = %q", c.BaseURL)
	}
	if c.HTTP == nil || c.HTTP.Timeout != 10*time.Second {
		t.Fatalf("expected 10s default timeout, got %v", c.HTTP)
	}
}

func TestGetSuccess(t *testing.T) {
	want := map[string]any{"status": "success", "data": []any{"series-1"}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("query"); got != "up" {
			t.Errorf("query = %q", got)
		}
		if got := r.Header.Get("User-Agent"); !strings.Contains(got, "cluster-observer") {
			t.Errorf("User-Agent = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(want)
	}))
	defer srv.Close()

	c := New(srv.URL)
	q := url.Values{"query": {"up"}}
	raw, err := c.Get(context.Background(), "/api/v1/query", q)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got["status"] != "success" {
		t.Fatalf("got = %v", got)
	}
}

func TestGetHTTPErrorsSanitized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`secret upstream payload with credentials`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	_, err := c.Get(context.Background(), "/api/v1/query", nil)
	if err == nil {
		t.Fatal("expected error")
	}
	msg := err.Error()
	if strings.Contains(msg, "secret") || strings.Contains(msg, srv.URL) {
		t.Fatalf("error leaks upstream body or URL: %q", msg)
	}
	if !strings.Contains(msg, "503") {
		t.Fatalf("error should include status: %q", msg)
	}
}

func TestGetTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	c.HTTP.Timeout = 50 * time.Millisecond
	_, err := c.Get(context.Background(), "/api/v1/query", nil)
	if err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestGetOversizedResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"pad":"` + strings.Repeat("a", 4<<20) + `"}`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	_, err := c.Get(context.Background(), "/api/v1/query", nil)
	if err == nil {
		t.Fatal("expected size limit error")
	}
	if !strings.Contains(err.Error(), "4MiB") {
		t.Fatalf("err = %v", err)
	}
}

func TestGetInvalidJSON(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`<html>not json</html>`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	_, err := c.Get(context.Background(), "/api/v1/query", nil)
	if err == nil {
		t.Fatal("expected invalid JSON error")
	}
}

func TestGetInvalidBaseURL(t *testing.T) {
	cases := map[string]string{
		"empty scheme": "ftp://example.com",
		"no host":      "http://",
		"blank":        "  ",
	}
	for name, base := range cases {
		c := New(base)
		if _, err := c.Get(context.Background(), "/x", nil); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestGetInvalidPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	if _, err := c.Get(context.Background(), "http://evil.example.com/steal", nil); err == nil {
		t.Fatal("expected absolute path to be rejected")
	}
	if _, err := c.Get(context.Background(), "http://%zz", nil); err == nil {
		t.Fatal("expected malformed path to be rejected")
	}
}

func TestGetContextCanceled(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	c := New(srv.URL)
	go func() {
		time.Sleep(20 * time.Millisecond)
		cancel()
	}()
	if _, err := c.Get(ctx, "/api/v1/query", nil); err == nil {
		t.Fatal("expected context cancellation error")
	}
}

func TestGetClientNotInitialized(t *testing.T) {
	c := &Client{BaseURL: "http://127.0.0.1:1"}
	if _, err := c.Get(context.Background(), "/x", nil); err == nil {
		t.Fatal("expected connection error")
	}
}

func TestGetRedirectDisabledBehavior(t *testing.T) {
	var redirects int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirects++
		if redirects == 1 {
			http.Redirect(w, r, "/api/v1/target", http.StatusFound)
			return
		}
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	raw, err := c.Get(context.Background(), "/api/v1/query", nil)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out["ok"] != true {
		t.Fatalf("got = %v", out)
	}
}
