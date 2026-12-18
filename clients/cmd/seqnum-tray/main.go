// Command seqnum-tray is the tray / menu bar client: left click = a new number to the clipboard, right click =
// the menu with the user's latest numbers.
//
// -new and -history run once without a tray and print the result (scripts and the smoke test).
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/andras-tim/seqnum-dispenser/clients/internal/api"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/config"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/i18n"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/platform"
	"github.com/andras-tim/seqnum-dispenser/clients/internal/tray"
)

// version is set at build time: -ldflags "-X main.version=..."
var version = "dev"

func main() {
	configPath := flag.String("config", envOr("SEQNUM_CONFIG", config.DefaultPath()), "config file")
	once := flag.Bool("new", false, "issue one number, print it and exit")
	history := flag.Bool("history", false, "print this user's latest numbers and exit")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}
	cfg, cfgErr := config.Load(*configPath)
	client := &api.Client{
		BaseURL:   cfg.ServerURL,
		Username:  cfg.Username,
		Host:      cfg.Host,
		UserAgent: platform.UserAgent(version),
		HTTP:      nil,
	}
	text := i18n.For(platform.Languages())
	switch {
	case *once:
		os.Exit(runNew(client, cfgErr))
	case *history:
		os.Exit(runHistory(client, cfgErr, text))
	}
	if err := platform.Init(text.T(i18n.AppName)); err != nil {
		log.Printf("notifications: %v", err)
	}
	runTray(client, cfgErr, text)
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func runNew(client *api.Client, cfgErr error) int {
	if cfgErr != nil {
		fmt.Fprintln(os.Stderr, cfgErr)
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	issued, err := client.New(ctx, api.NewIdempotencyKey())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	fmt.Println(issued.Number)
	return 0
}

func runHistory(client *api.Client, cfgErr error, text i18n.Messages) int {
	if cfgErr != nil {
		fmt.Fprintln(os.Stderr, cfgErr)
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	h, err := client.History(ctx, tray.RecentCount)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	for _, it := range h.Items {
		fmt.Println(tray.Label(it, time.Now(), nil, text, func(t time.Time) string {
			if s := platform.FormatTime(t); s != "" {
				return s
			}
			return text.Date(t)
		}))
	}
	return 0
}
