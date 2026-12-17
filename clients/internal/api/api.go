// Package api is the HTTP client of the seqnum-dispenser server.
package api

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Issued is one issued number, as the server returns it.
type Issued struct {
	Number     string `json:"number"`
	Year       int    `json:"year"`
	N          int    `json:"n"`
	IssuedAt   string `json:"issued_at"`
	Username   string `json:"username"`
	Host       string `json:"host"`
	RemoteAddr string `json:"remote_addr"`
	UserAgent  string `json:"user_agent"`
}

// Time parses IssuedAt; the zero time when it does not parse.
func (i Issued) Time() time.Time {
	t, err := time.Parse(time.RFC3339, i.IssuedAt)
	if err != nil {
		return time.Time{}
	}
	return t
}

// History is one page of issued numbers, newest first.
type History struct {
	Items []Issued `json:"items"`
	Page  int      `json:"page"`
	Size  int      `json:"size"`
	Total int      `json:"total"`
}

// Client talks to one server as one user from one machine.
type Client struct {
	BaseURL   string // e.g. http://server.example/seqnum/
	Username  string
	Host      string
	UserAgent string
	HTTP      *http.Client
}

// Error is a non-2xx answer of the server.
type Error struct {
	Status int
	Detail string
}

func (e *Error) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("server answered %d: %s", e.Status, e.Detail)
	}
	return fmt.Sprintf("server answered %d", e.Status)
}

// NewIdempotencyKey returns a random UUIDv4 string.
func NewIdempotencyKey() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func (c *Client) url(path string, query url.Values) (string, error) {
	base, err := url.Parse(c.BaseURL)
	if err != nil {
		return "", fmt.Errorf("server URL: %w", err)
	}
	if base.Scheme != "http" && base.Scheme != "https" {
		return "", errors.New("server URL must start with http:// or https://")
	}
	if !strings.HasSuffix(base.Path, "/") {
		base.Path += "/"
	}
	u := base.ResolveReference(&url.URL{Path: path})
	u.RawQuery = query.Encode()
	return u.String(), nil
}

func (c *Client) do(req *http.Request, out any) error {
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("X-Remote-User", c.Username)
	req.Header.Set("Accept", "application/json")
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var detail struct {
			Detail any `json:"detail"`
		}
		_ = json.Unmarshal(body, &detail)
		text := ""
		if s, ok := detail.Detail.(string); ok {
			text = s
		}
		return &Error{Status: resp.StatusCode, Detail: text}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("unexpected answer: %w", err)
	}
	return nil
}

// New issues the next number. The same idempotency key always gets the same number back, so a retry with
// it is safe; an empty key skips that.
func (c *Client) New(ctx context.Context, idempotencyKey string) (Issued, error) {
	var out Issued
	u, err := c.url("api/new", nil)
	if err != nil {
		return out, err
	}
	payload, _ := json.Marshal(map[string]string{"host": c.Host})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, strings.NewReader(string(payload)))
	if err != nil {
		return out, err
	}
	req.Header.Set("Content-Type", "application/json")
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	err = c.do(req, &out)
	return out, err
}

// History returns the newest `size` numbers of this client's user.
func (c *Client) History(ctx context.Context, size int) (History, error) {
	var out History
	u, err := c.url("api/history/"+url.PathEscape(c.Username), url.Values{"size": {fmt.Sprint(size)}})
	if err != nil {
		return out, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return out, err
	}
	err = c.do(req, &out)
	return out, err
}

// HistoryPage is the web UI address of this user's history.
func (c *Client) HistoryPage() (string, error) {
	return c.url("", url.Values{"user": {c.Username}})
}
