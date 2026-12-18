// Package tray is the tray app's logic, apart from the tray library, so it is testable on any OS.
package tray

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/andras-tim/seqnum-dispenser/clients/internal/api"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/i18n"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/platform"
)

// RecentCount is how many of the user's numbers the menu lists.
const RecentCount = 5

// Numbers is the server, as the controller sees it.
type Numbers interface {
	New(ctx context.Context, idempotencyKey string) (api.Issued, error)
	History(ctx context.Context, size int) (api.History, error)
}

// View is the tray menu, as the controller sees it.
type View interface {
	SetRecent(labels []string)
	SetStatus(text string) // "" hides it
	SetBusy(busy bool)
}

// Controller handles the clicks.
type Controller struct {
	Numbers  Numbers
	Platform platform.Platform
	View     View
	Timeout  time.Duration
	Location *time.Location // for the menu labels; nil = local time
	Text     i18n.Messages
	// FormatTime is the OS's date and time format; nil or "" falls back to Text.Date.
	FormatTime func(time.Time) string

	mu     sync.Mutex
	busy   bool
	recent []api.Issued
}

func (c *Controller) ctx() (context.Context, context.CancelFunc) {
	t := c.Timeout
	if t == 0 {
		t = 10 * time.Second
	}
	return context.WithTimeout(context.Background(), t)
}

// Label is a number's menu text, e.g. "2026-0042   December 17, 2026 at 10:42".
func Label(i api.Issued, loc *time.Location, format func(time.Time) string) string {
	t := i.Time()
	if t.IsZero() {
		return i.Number
	}
	if loc == nil {
		loc = time.Local
	}
	return fmt.Sprintf("%s   %s", i.Number, format(t.In(loc)))
}

// retryable: the request may not have reached the server, so the same idempotency key may try again.
func retryable(err error) bool {
	var netErr net.Error
	var apiErr *api.Error
	if errors.As(err, &apiErr) {
		return apiErr.Status >= 500
	}
	return errors.As(err, &netErr)
}

// NewNumber issues a number, copies it and notifies. One request at a time: a click while busy is ignored.
func (c *Controller) NewNumber() (api.Issued, error) {
	c.mu.Lock()
	if c.busy {
		c.mu.Unlock()
		return api.Issued{}, errors.New(c.Text.T(i18n.Busy))
	}
	c.busy = true
	c.mu.Unlock()
	c.View.SetBusy(true)
	defer func() {
		c.mu.Lock()
		c.busy = false
		c.mu.Unlock()
		c.View.SetBusy(false)
	}()

	key := api.NewIdempotencyKey()
	var issued api.Issued
	var err error
	for attempt := range 2 { // a retry with the same key cannot get a second number
		ctx, cancel := c.ctx()
		issued, err = c.Numbers.New(ctx, key)
		cancel()
		if err == nil || !retryable(err) || attempt == 1 {
			break
		}
		time.Sleep(time.Second)
	}
	if err != nil {
		c.View.SetStatus(c.Text.T(i18n.RequestFailed, "error", err.Error()))
		_ = c.Platform.Notify(c.Text.T(i18n.NoNewNumber), err.Error())
		return issued, err
	}
	c.View.SetStatus("")
	body := c.Text.T(i18n.Copied)
	if cerr := c.Platform.CopyText(issued.Number); cerr != nil {
		body = c.Text.T(i18n.NotCopied, "error", cerr.Error())
	}
	_ = c.Platform.Notify(c.Text.T(i18n.NextNumber, "number", issued.Number), body)
	c.mu.Lock()
	c.recent = append([]api.Issued{issued}, c.recent...)
	if len(c.recent) > RecentCount {
		c.recent = c.recent[:RecentCount]
	}
	c.mu.Unlock()
	c.showRecent()
	go c.Refresh() // the server's view also has the numbers this user got on other machines
	return issued, nil
}

// Refresh reloads the user's latest numbers from the server.
func (c *Controller) Refresh() error {
	ctx, cancel := c.ctx()
	defer cancel()
	h, err := c.Numbers.History(ctx, RecentCount)
	if err != nil {
		c.View.SetStatus(c.Text.T(i18n.Unreachable, "error", err.Error()))
		return err
	}
	c.View.SetStatus("")
	c.mu.Lock()
	c.recent = h.Items
	c.mu.Unlock()
	c.showRecent()
	return nil
}

func (c *Controller) format(t time.Time) string {
	if c.FormatTime != nil {
		if s := c.FormatTime(t); s != "" {
			return s
		}
	}
	return c.Text.Date(t)
}

func (c *Controller) showRecent() {
	c.mu.Lock()
	labels := make([]string, len(c.recent))
	for i, it := range c.recent {
		labels[i] = Label(it, c.Location, c.format)
	}
	c.mu.Unlock()
	c.View.SetRecent(labels)
}

// CopyRecent copies the i-th listed number again.
func (c *Controller) CopyRecent(i int) error {
	c.mu.Lock()
	if i < 0 || i >= len(c.recent) {
		c.mu.Unlock()
		return errors.New(c.Text.T(i18n.NoSuchNumber))
	}
	number := c.recent[i].Number
	c.mu.Unlock()
	if err := c.Platform.CopyText(number); err != nil {
		return err
	}
	return c.Platform.Notify(number, c.Text.T(i18n.Copied))
}
