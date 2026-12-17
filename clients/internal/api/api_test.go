package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
)

type seen struct {
	method, path, query string
	headers             http.Header
	body                string
}

func server(t *testing.T, status int, answer string) (*httptest.Server, *seen) {
	t.Helper()
	s := &seen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*s = seen{r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Clone(), string(body)}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, answer)
	}))
	t.Cleanup(srv.Close)
	return srv, s
}

func client(base string) *Client {
	return &Client{BaseURL: base, Username: "jdoe", Host: "pc1", UserAgent: "seqnum-tray/test (test; amd64)"}
}

func TestNewSendsTheHeadersAndHost(t *testing.T) {
	srv, s := server(t, 201, `{"number":"2026-0042","year":2026,"n":42,"issued_at":"2026-06-01T10:00:00Z"}`)
	got, err := client(srv.URL+"/seqnum").New(context.Background(), "key-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Number != "2026-0042" || got.N != 42 {
		t.Errorf("got %+v", got)
	}
	if s.method != http.MethodPost || s.path != "/seqnum/api/new" {
		t.Errorf("request %s %s", s.method, s.path)
	}
	for header, want := range map[string]string{
		"X-Remote-User":   "jdoe",
		"Idempotency-Key": "key-1",
		"User-Agent":      "seqnum-tray/test (test; amd64)",
		"Content-Type":    "application/json",
	} {
		if s.headers.Get(header) != want {
			t.Errorf("%s = %q, want %q", header, s.headers.Get(header), want)
		}
	}
	var body map[string]string
	if err := json.Unmarshal([]byte(s.body), &body); err != nil || body["host"] != "pc1" || len(body) != 1 {
		t.Errorf("body %q", s.body)
	}
}

func TestNewWithoutKeySendsNoHeader(t *testing.T) {
	srv, s := server(t, 201, `{"number":"2026-0001"}`)
	if _, err := client(srv.URL+"/").New(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.headers["Idempotency-Key"]; ok {
		t.Error("an empty key must not be sent")
	}
}

func TestErrorCarriesStatusAndDetail(t *testing.T) {
	srv, _ := server(t, 400, `{"detail":"X-Remote-User header is missing or empty"}`)
	_, err := client(srv.URL).New(context.Background(), "")
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Status != 400 || apiErr.Detail == "" {
		t.Fatalf("err = %v", err)
	}
}

func TestValidationErrorWithListDetail(t *testing.T) {
	srv, _ := server(t, 422, `{"detail":[{"msg":"bad"}]}`)
	_, err := client(srv.URL).New(context.Background(), "")
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Status != 422 || apiErr.Error() != "server answered 422" {
		t.Fatalf("err = %v", err)
	}
}

func TestBadJSONIsAnError(t *testing.T) {
	srv, _ := server(t, 200, `not json`)
	if _, err := client(srv.URL).History(context.Background(), 5); err == nil {
		t.Fatal("want an error")
	}
}

func TestHistoryAsksForTheUser(t *testing.T) {
	srv, s := server(t, 200, `{"items":[{"number":"2026-0002"},{"number":"2026-0001"}],"page":1,"size":5,"total":2}`)
	h, err := client(srv.URL+"/seqnum/").History(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if s.method != http.MethodGet || s.path != "/seqnum/api/history/jdoe" || s.query != "size=5" {
		t.Errorf("request %s %s?%s", s.method, s.path, s.query)
	}
	if len(h.Items) != 2 || h.Total != 2 {
		t.Errorf("got %+v", h)
	}
	if s.headers.Get("X-Remote-User") != "jdoe" {
		t.Error("history sends the user too")
	}
}

func TestBadServerURL(t *testing.T) {
	for _, base := range []string{"", "server/seqnum", "ftp://server/"} {
		if _, err := client(base).New(context.Background(), ""); err == nil {
			t.Errorf("%q: want an error", base)
		}
	}
}

func TestHistoryPage(t *testing.T) {
	got, err := client("http://server.example/seqnum").HistoryPage()
	if err != nil || got != "http://server.example/seqnum/?user=jdoe" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestIdempotencyKeyIsAUUIDv4(t *testing.T) {
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	a, b := NewIdempotencyKey(), NewIdempotencyKey()
	if !re.MatchString(a) || a == b {
		t.Fatalf("%q, %q", a, b)
	}
}

func TestIssuedTime(t *testing.T) {
	if (Issued{IssuedAt: "2026-06-01T10:00:00Z"}).Time().IsZero() {
		t.Error("parses RFC 3339")
	}
	if !(Issued{IssuedAt: "bad"}).Time().IsZero() {
		t.Error("bad time is zero")
	}
}
