package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	cfg, err := Load(write(t, `{"server_url": "http://server.example/seqnum/", "host": "pc1.example"}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ServerURL != "http://server.example/seqnum/" || cfg.Host != "pc1.example" || cfg.Username == "" {
		t.Errorf("got %+v", cfg)
	}
}

func TestLoadFallsBackToTheOSHostName(t *testing.T) {
	cfg, err := Load(write(t, `{"server_url": "http://s/"}`))
	if err != nil {
		t.Fatal(err)
	}
	host, _ := os.Hostname()
	if cfg.Host != Sanitize(host) {
		t.Errorf("host %q, want %q", cfg.Host, Sanitize(host))
	}
}

func TestLoadErrors(t *testing.T) {
	for name, content := range map[string]string{
		"no server_url": `{"host": "pc1"}`,
		"blank":         `{"server_url": "  "}`,
		"not json":      `server_url=x`,
	} {
		if _, err := Load(write(t, content)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	if _, err := Load(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Error("missing file: want an error")
	}
}

func TestUsernameIsNotReadFromTheFile(t *testing.T) {
	cfg, err := Load(write(t, `{"server_url": "http://s/", "Username": "someone-else"}`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Username == "someone-else" {
		t.Error("the user name must come from the OS")
	}
}

func TestSanitize(t *testing.T) {
	for in, want := range map[string]string{
		"pc1.example":           "pc1.example",
		" MAC Book Pro ":        "MAC-Book-Pro",
		"név":                   "n-v",
		"a/b\\c":                "a-b-c",
		strings.Repeat("x", 70): strings.Repeat("x", 64),
		"---":                   "",
	} {
		if got := Sanitize(in); got != want {
			t.Errorf("Sanitize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStripDomain(t *testing.T) {
	for in, want := range map[string]string{`OFFICE\jdoe`: "jdoe", "jdoe": "jdoe", `a\b\c`: "c"} {
		if got := StripDomain(in); got != want {
			t.Errorf("StripDomain(%q) = %q", in, got)
		}
	}
}

func TestDefaultPathEndsInTheAppDir(t *testing.T) {
	if !strings.HasSuffix(DefaultPath(), filepath.Join(AppDir, "config.json")) {
		t.Error(DefaultPath())
	}
}
