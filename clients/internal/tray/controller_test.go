package tray

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/andras-tim/seqnum-dispenser/clients/internal/api"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/i18n"
)

type fakeNumbers struct {
	mu      sync.Mutex
	errs    []error // returned by New, in order, before succeeding
	keys    []string
	next    int
	history []api.Issued
	histErr error
	block   chan struct{}
}

func (f *fakeNumbers) New(_ context.Context, key string) (api.Issued, error) {
	if f.block != nil {
		<-f.block
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.keys = append(f.keys, key)
	if len(f.errs) > 0 {
		err := f.errs[0]
		f.errs = f.errs[1:]
		return api.Issued{}, err
	}
	f.next++
	return api.Issued{Number: fmt.Sprintf("2026-%04d", f.next), N: f.next, IssuedAt: "2026-06-01T08:00:00Z"}, nil
}

func (f *fakeNumbers) History(context.Context, int) (api.History, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return api.History{Items: f.history}, f.histErr
}

type fakePlatform struct {
	mu       sync.Mutex
	copied   []string
	notified []string
	copyErr  error
}

func (p *fakePlatform) Notify(title, body string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.notified = append(p.notified, title+" | "+body)
	return nil
}

func (p *fakePlatform) CopyText(text string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.copyErr != nil {
		return p.copyErr
	}
	p.copied = append(p.copied, text)
	return nil
}

func (p *fakePlatform) OpenURL(string) error { return nil }

type fakeView struct {
	mu     sync.Mutex
	recent []string
	status string
}

func (v *fakeView) SetRecent(labels []string) { v.mu.Lock(); v.recent = labels; v.mu.Unlock() }
func (v *fakeView) SetStatus(text string)     { v.mu.Lock(); v.status = text; v.mu.Unlock() }
func (v *fakeView) SetBusy(bool)              {}

func setup() (*Controller, *fakeNumbers, *fakePlatform, *fakeView) {
	n, p, v := &fakeNumbers{}, &fakePlatform{}, &fakeView{}
	return &Controller{Numbers: n, Platform: p, View: v, Location: time.UTC, Text: i18n.For(nil)}, n, p, v
}

func TestNewNumberCopiesAndNotifies(t *testing.T) {
	c, _, p, v := setup()
	got, err := c.NewNumber()
	if err != nil {
		t.Fatal(err)
	}
	if len(p.copied) != 1 || p.copied[0] != got.Number {
		t.Errorf("copied %v", p.copied)
	}
	if len(p.notified) != 1 || p.notified[0] != "Next number: "+got.Number+" | Copied to the clipboard." {
		t.Errorf("notified %v", p.notified)
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.recent) == 0 || !strings.HasPrefix(v.recent[0], got.Number) {
		t.Errorf("recent %v", v.recent)
	}
}

func TestNetworkErrorIsRetriedWithTheSameKey(t *testing.T) {
	c, n, _, _ := setup()
	n.errs = []error{&net.OpError{Op: "dial", Err: errors.New("refused")}}
	if _, err := c.NewNumber(); err != nil {
		t.Fatal(err)
	}
	if len(n.keys) != 2 || n.keys[0] != n.keys[1] || n.keys[0] == "" {
		t.Errorf("keys %v", n.keys)
	}
}

func TestClientErrorIsNotRetried(t *testing.T) {
	c, n, p, v := setup()
	n.errs = []error{&api.Error{Status: 400, Detail: "X-Remote-User header is missing or empty"}}
	if _, err := c.NewNumber(); err == nil {
		t.Fatal("want an error")
	}
	if len(n.keys) != 1 {
		t.Errorf("keys %v", n.keys)
	}
	if len(p.copied) != 0 || len(p.notified) != 1 || !strings.HasPrefix(p.notified[0], "No new number") {
		t.Errorf("copied %v, notified %v", p.copied, p.notified)
	}
	if !strings.Contains(v.status, "400") {
		t.Errorf("status %q", v.status)
	}
}

func TestEachClickGetsItsOwnKey(t *testing.T) {
	c, n, _, _ := setup()
	_, _ = c.NewNumber()
	_, _ = c.NewNumber()
	if len(n.keys) != 2 || n.keys[0] == n.keys[1] {
		t.Errorf("keys %v", n.keys)
	}
}

func TestClickWhileBusyIsIgnored(t *testing.T) {
	c, n, _, _ := setup()
	n.block = make(chan struct{})
	done := make(chan struct{})
	go func() { _, _ = c.NewNumber(); close(done) }()
	for i := 0; i < 100; i++ { // wait until the first request is in flight
		c.mu.Lock()
		busy := c.busy
		c.mu.Unlock()
		if busy {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if _, err := c.NewNumber(); err == nil {
		t.Error("a second click while busy must not issue")
	}
	close(n.block)
	<-done
}

func TestCopyFailureStillNotifiesTheNumber(t *testing.T) {
	c, _, p, _ := setup()
	p.copyErr = errors.New("no clipboard")
	got, err := c.NewNumber()
	if err != nil {
		t.Fatal(err)
	}
	if len(p.notified) != 1 || !strings.Contains(p.notified[0], got.Number) || !strings.Contains(p.notified[0], "Not copied") {
		t.Errorf("notified %v", p.notified)
	}
}

func TestRefreshAndCopyRecent(t *testing.T) {
	c, n, p, v := setup()
	n.history = []api.Issued{
		{Number: "2026-0002", IssuedAt: "2026-12-17T09:42:00Z"},
		{Number: "2026-0001", IssuedAt: "2026-12-16T08:00:00Z"},
	}
	if err := c.Refresh(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"2026-0002   Dec 17 09:42", "2026-0001   Dec 16 08:00"}; strings.Join(v.recent, ",") != strings.Join(want, ",") {
		t.Errorf("recent %v", v.recent)
	}
	if err := c.CopyRecent(1); err != nil || p.copied[0] != "2026-0001" {
		t.Errorf("copy recent: %v %v", err, p.copied)
	}
	if err := c.CopyRecent(5); err == nil {
		t.Error("out of range")
	}
}

func TestRefreshErrorShowsStatus(t *testing.T) {
	c, n, _, v := setup()
	n.histErr = errors.New("connection refused")
	if err := c.Refresh(); err == nil {
		t.Fatal("want an error")
	}
	if !strings.Contains(v.status, "connection refused") {
		t.Errorf("status %q", v.status)
	}
}

func TestLabelWithoutTimeIsTheNumber(t *testing.T) {
	if got := Label(api.Issued{Number: "2026-0001"}, time.Now(), nil, i18n.For(nil), i18n.For(nil).Date); got != "2026-0001" {
		t.Error(got)
	}
}

func TestHungarianTexts(t *testing.T) {
	c, _, p, _ := setup()
	c.Text = i18n.For([]string{"hu-HU"})
	got, err := c.NewNumber()
	if err != nil {
		t.Fatal(err)
	}
	if want := "Következő sorszám: " + got.Number + " | A vágólapra másolva."; p.notified[0] != want {
		t.Errorf("notified %q, want %q", p.notified[0], want)
	}
	label := Label(got, time.Date(2026, 6, 2, 9, 0, 0, 0, time.UTC), time.UTC, c.Text, c.Text.Date)
	if want := got.Number + "   jún. 1. 08:00"; label != want {
		t.Errorf("label %q, want %q", label, want)
	}
}

func TestOSTimeFormatWins(t *testing.T) {
	c, _, _, _ := setup()
	c.FormatTime = func(time.Time) string { return "OS" }
	if got := c.format(time.Now()); got != "OS" {
		t.Errorf("%q", got)
	}
	c.FormatTime = func(time.Time) string { return "" }
	if got := c.format(time.Date(2026, 12, 17, 10, 42, 0, 0, time.UTC)); got != "Dec 17 10:42" {
		t.Errorf("fallback %q", got)
	}
}

func TestWhenIsRelativeWithinTheDay(t *testing.T) {
	en, hu := i18n.For(nil), i18n.For([]string{"hu"})
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	format := func(time.Time) string { return "OS date" }
	cases := []struct {
		t      time.Time
		en, hu string
	}{
		{now.Add(-30 * time.Second), "30 seconds ago", "30 másodperce"},
		{now.Add(-time.Second), "1 second ago", "1 másodperce"},
		{now.Add(-time.Minute), "1 minute ago", "1 perce"},
		{now.Add(-55 * time.Minute), "55 minutes ago", "55 perce"},
		{now.Add(-61 * time.Minute), "1 hour ago", "1 órája"},
		{now.Add(-11*time.Hour - 50*time.Minute), "11 hours ago", "11 órája"},
		{now.Add(-12*time.Hour - time.Minute), "OS date", "OS date"}, // yesterday 23:59
	}
	for _, c := range cases {
		if got := When(c.t, now, en, format); got != c.en {
			t.Errorf("en %v: %q, want %q", c.t, got, c.en)
		}
		if got := When(c.t, now, hu, format); got != c.hu {
			t.Errorf("hu %v: %q, want %q", c.t, got, c.hu)
		}
	}
}
