package httpi_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yuce/go-httpi"
)

// mockDoer is a test double that implements httpi.Doer.
type mockDoer struct {
	resp *http.Response
	err  error
	got  *http.Request // records the last request passed to Do
}

func (m *mockDoer) Do(req *http.Request) (*http.Response, error) {
	m.got = req
	return m.resp, m.err
}

// fetch performs an HTTP GET via the given Doer and returns the response body.
// It only depends on the httpi.Doer interface, not on *http.Client.
func fetch(t *testing.T, d httpi.Doer, url string) string {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("NewRequestWithContext: %v", err)
	}
	resp, err := d.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	return string(body)
}

// Compile-time assertions that the standard http.Client (and *http.Transport's
// Do method via http.Client) satisfy the httpi.Doer interface.
var (
	_ httpi.Doer = (*http.Client)(nil)
	_ httpi.Doer = (*mockDoer)(nil)
)

func TestDoWithHTTPServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.Write([]byte("hello from server"))
	}))
	t.Cleanup(srv.Close)

	var d httpi.Doer = srv.Client() // *http.Client satisfies httpi.Doer

	if got := fetch(t, d, srv.URL); got != "hello from server" {
		t.Errorf("body = %q, want %q", got, "hello from server")
	}
}

func TestDoWithCacheKeyHeader(t *testing.T) {
	var gotKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get(httpi.CacheKey)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	d := srv.Client()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatalf("NewRequestWithContext: %v", err)
	}
	req.Header.Set(httpi.CacheKey, "cache-key-123")

	resp, err := d.Do(req)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer resp.Body.Close()

	if gotKey != "cache-key-123" {
		t.Errorf("server saw CacheKey = %q, want %q", gotKey, "cache-key-123")
	}
	if httpi.CacheKey != "X-Httpi-Cache-Key" {
		t.Errorf("CacheKey = %q, want %q", httpi.CacheKey, "X-Httpi-Cache-Key")
	}
}

func TestDoWithMockDoer(t *testing.T) {
	want := &http.Response{
		StatusCode: http.StatusTeapot,
		Body:       io.NopCloser(strings.NewReader("i'm a teapot")),
	}
	m := &mockDoer{resp: want}

	var d httpi.Doer = m // any Doer implementation works

	if got := fetch(t, d, "http://example.com/tea"); got != "i'm a teapot" {
		t.Errorf("body = %q, want %q", got, "i'm a teapot")
	}
	if m.got == nil || m.got.URL.String() != "http://example.com/tea" {
		t.Errorf("mock did not receive the expected request, got %v", m.got)
	}
}

func TestDoPropagatesError(t *testing.T) {
	wantErr := context.DeadlineExceeded
	m := &mockDoer{err: wantErr}

	var d httpi.Doer = m
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com", nil)
	if err != nil {
		t.Fatalf("NewRequestWithContext: %v", err)
	}
	_, err = d.Do(req)
	if err != wantErr {
		t.Errorf("err = %v, want %v", err, wantErr)
	}
}