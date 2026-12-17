// Package config reads the client settings: a JSON file the deployment writes, no UI.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// AppDir is the directory name of the config file under the OS's system-wide config location.
const AppDir = "seqnum-dispenser"

// Config holds the client settings.
type Config struct {
	ServerURL string `json:"server_url"`
	Host      string `json:"host"`
	// Username is not read from the file: it is always the OS login name of the session.
	Username string `json:"-"`
}

var invalidName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// Sanitize turns a host or user name into what the server accepts: 1-64 chars of A-Z a-z 0-9 . _ -
func Sanitize(name string) string {
	name = strings.Trim(invalidName.ReplaceAllString(strings.TrimSpace(name), "-"), "-")
	if len(name) > 64 {
		name = name[:64]
	}
	return name
}

// StripDomain drops a Windows "DOMAIN\" prefix of a login name.
func StripDomain(login string) string {
	if i := strings.LastIndex(login, `\`); i >= 0 {
		return login[i+1:]
	}
	return login
}

// DefaultPath is the system-wide config file of this OS.
func DefaultPath() string {
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join("/Library/Application Support", AppDir, "config.json")
	case "windows":
		base := os.Getenv("ProgramData")
		if base == "" {
			base = `C:\ProgramData`
		}
		return filepath.Join(base, AppDir, "config.json")
	default:
		base := os.Getenv("XDG_CONFIG_HOME")
		if base == "" {
			home, _ := os.UserHomeDir()
			base = filepath.Join(home, ".config")
		}
		return filepath.Join(base, AppDir, "config.json")
	}
}

// LoginName is the OS login name of the running session.
func LoginName() (string, error) {
	if runtime.GOOS == "windows" {
		if name := os.Getenv("USERNAME"); name != "" {
			return name, nil
		}
	}
	u, err := user.Current()
	if err != nil {
		// no passwd entry (e.g. a container user): the login shell's variables
		for _, name := range []string{"USER", "LOGNAME"} {
			if v := os.Getenv(name); v != "" {
				return v, nil
			}
		}
		return "", err
	}
	return StripDomain(u.Username), nil
}

// Load reads the config file and fills in the host and user names.
func Load(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	if strings.TrimSpace(cfg.ServerURL) == "" {
		return cfg, fmt.Errorf("config %s: server_url is missing", path)
	}
	return Complete(cfg)
}

// Complete fills in the host from the OS when the file has none, and the user name of the session.
func Complete(cfg Config) (Config, error) {
	if cfg.Host == "" {
		host, err := os.Hostname()
		if err != nil {
			return cfg, err
		}
		cfg.Host = host
	}
	cfg.Host = Sanitize(cfg.Host)
	if cfg.Username == "" {
		login, err := LoginName()
		if err != nil {
			return cfg, err
		}
		cfg.Username = login
	}
	cfg.Username = Sanitize(cfg.Username)
	if cfg.Host == "" || cfg.Username == "" {
		return cfg, errors.New("cannot tell the host or the user name")
	}
	return cfg, nil
}
