// Package i18n holds the tray app's texts, one flat i18next-style JSON per language (lang/<lang>.json, `{{name}}`
// placeholders); the language comes from the OS settings.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"
)

//go:embed lang/*.json
var files embed.FS

// Text keys.
const (
	AppName       = "app_name"
	TooltipIdle   = "tooltip_idle"
	TooltipBusy   = "tooltip_busy"
	CopyAgainHint = "copy_again_hint"
	NewNumber     = "new_number"
	NewNumberHint = "new_number_hint"
	OpenHistory   = "open_history"
	OpenHint      = "open_hint"
	Quit          = "quit"
	Busy          = "busy"
	NoSuchNumber  = "no_such_number"
	RequestFailed = "request_failed" // {{error}}
	NoNewNumber   = "no_new_number"
	Copied        = "copied"
	NotCopied     = "not_copied"  // {{error}}
	NextNumber    = "next_number" // {{number}}
	Unreachable   = "unreachable" // {{error}}
	MenuTitle     = "menu_title"
	NoNumbers     = "no_numbers"
	SecondsAgo    = "seconds_ago" // plural: _one, _other; {{count}}
	MinutesAgo    = "minutes_ago" // plural: _one, _other; {{count}}
	HoursAgo      = "hours_ago"   // plural: _one, _other; {{count}}
	NotifyOff     = "notifications_off"
	NotifyOffText = "notifications_off_text"
	OpenSettings  = "open_settings"
	Later         = "later"
	months        = "months" // twelve short names, space separated
	date          = "date"   // {{month}} {{day}} {{time}}
)

// Keys lists every key the code uses; the tests check that each language has them all.
var Keys = []string{
	AppName, TooltipIdle, TooltipBusy, CopyAgainHint, NewNumber, NewNumberHint, OpenHistory, OpenHint, Quit,
	Busy, NoSuchNumber, RequestFailed, NoNewNumber, Copied, NotCopied, NextNumber, Unreachable, MenuTitle,
	NoNumbers, SecondsAgo + "_one", SecondsAgo + "_other", MinutesAgo + "_one", MinutesAgo + "_other", HoursAgo + "_one", HoursAgo + "_other", months,
	date, NotifyOff, NotifyOffText, OpenSettings, Later,
}

// Languages are the ones with a file; English is the fallback, Hungarian is always complete too.
var Languages = []string{"en", "hu"}

// Messages are one language's texts.
type Messages struct {
	Lang  string
	texts map[string]string
}

// Load reads a language's file.
func Load(lang string) (Messages, error) {
	data, err := files.ReadFile("lang/" + lang + ".json")
	if err != nil {
		return Messages{}, fmt.Errorf("no texts for %q", lang)
	}
	var texts map[string]string
	if err := json.Unmarshal(data, &texts); err != nil {
		return Messages{}, fmt.Errorf("lang/%s.json: %w", lang, err)
	}
	return Messages{Lang: lang, texts: texts}, nil
}

// For picks the first language of the OS's preference list that the app has (tags like "hu-HU", "hu_HU.UTF-8",
// "en"); English when none.
func For(tags []string) Messages {
	lang := Languages[0]
	for _, tag := range tags {
		if p := primary(tag); contains(Languages, p) {
			lang = p
			break
		}
	}
	m, err := Load(lang)
	if err != nil {
		panic(err) // the embedded files are checked by the tests
	}
	return m
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func primary(tag string) string {
	tag = strings.ToLower(strings.TrimSpace(tag))
	if i := strings.IndexAny(tag, "-_.@"); i >= 0 {
		tag = tag[:i]
	}
	return tag
}

// T is a text with its `{{name}}` placeholders filled from name, value pairs; a missing key shows itself.
func (m Messages) T(key string, pairs ...string) string {
	text, ok := m.texts[key]
	if !ok {
		return key
	}
	for i := 0; i+1 < len(pairs); i += 2 {
		text = strings.ReplaceAll(text, "{{"+pairs[i]+"}}", pairs[i+1])
	}
	return text
}

// N is a text with a count: the i18next plural form <key>_one or <key>_other, {{count}} filled.
func (m Messages) N(key string, count int, pairs ...string) string {
	form := key + "_other"
	if count == 1 {
		form = key + "_one"
	}
	if _, ok := m.texts[form]; !ok {
		form = key
	}
	return m.T(form, append([]string{"count", strconv.Itoa(count)}, pairs...)...)
}

// Date is a short month, day and time, e.g. "Dec 17 10:42".
func (m Messages) Date(t time.Time) string {
	month := strconv.Itoa(int(t.Month()))
	if names := strings.Fields(m.T(months)); len(names) == 12 {
		month = names[t.Month()-1]
	}
	return m.T(date, "month", month, "day", strconv.Itoa(t.Day()), "time", t.Format("15:04"))
}
