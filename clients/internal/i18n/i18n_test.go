package i18n

import (
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestFor(t *testing.T) {
	cases := []struct {
		name string
		tags []string
		want string
	}{
		{"empty", nil, "en"},
		{"macOS list", []string{"hu-HU", "en-US"}, "hu"},
		{"POSIX locale", []string{"hu_HU.UTF-8"}, "hu"},
		{"unknown first", []string{"de-DE", "hu"}, "hu"},
		{"english first", []string{"en-GB", "hu-HU"}, "en"},
		{"none known", []string{"de", "fr"}, "en"},
		{"C locale", []string{"C"}, "en"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := For(c.tags).Lang; got != c.want {
				t.Errorf("For(%q) = %s, want %s", c.tags, got, c.want)
			}
		})
	}
}

func TestEveryLanguageHasEveryKey(t *testing.T) {
	en, err := Load("en")
	if err != nil {
		t.Fatal(err)
	}
	for _, lang := range Languages {
		m, err := Load(lang)
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range Keys {
			if m.T(key) == key {
				t.Errorf("%s: no %q", lang, key)
			}
		}
		for key := range m.texts {
			if _, ok := en.texts[key]; !ok {
				t.Errorf("%s: %q is not an English key", lang, key)
			}
		}
		if n := len(strings.Fields(m.T(months))); n != 12 {
			t.Errorf("%s: %d month names", lang, n)
		}
	}
}

func TestDate(t *testing.T) {
	ts := time.Date(2026, 12, 17, 10, 42, 0, 0, time.UTC)
	if got := For([]string{"en"}).Date(ts); got != "Dec 17 10:42" {
		t.Errorf("en: %q", got)
	}
	if got := For([]string{"hu"}).Date(ts); got != "dec. 17. 10:42" {
		t.Errorf("hu: %q", got)
	}
}

func TestPlaceholders(t *testing.T) {
	if got := For(nil).T(NextNumber, "number", "2026-0042"); got != "Next number: 2026-0042" {
		t.Errorf("%q", got)
	}
	if got := For(nil).T("nope"); got != "nope" {
		t.Errorf("missing key: %q", got)
	}
}

// A placeholder in English is in every other language too, and none is left unfilled by a typo.
func TestSamePlaceholders(t *testing.T) {
	en, _ := Load("en")
	re := regexp.MustCompile(`{{\w+}}`)
	for _, lang := range Languages[1:] {
		m, _ := Load(lang)
		for key, text := range en.texts {
			want, got := re.FindAllString(text, -1), re.FindAllString(m.texts[key], -1)
			sort.Strings(want)
			sort.Strings(got)
			if strings.Join(want, ",") != strings.Join(got, ",") {
				t.Errorf("%s %s: placeholders %v, English has %v", lang, key, got, want)
			}
		}
	}
}
