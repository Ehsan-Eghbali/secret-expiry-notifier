package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// AppConfig holds all runtime configuration for the service.
type AppConfig struct {
	// Inputs
	Endpoints []string // host[:port], default port=443 when omitted

	// Scheduling & timeouts
	Interval time.Duration
	Timeout  time.Duration

	// Policy thresholds (days)
	WarnDays     int
	CriticalDays int
	PanicDays    int

	// Notifications
	SlackWebhookURL string

	// Dedupe policy (hours)
	DedupeHours int
}

// LoadFromEnv loads configuration from environment variables.
// Required: TLS_ENDPOINTS (comma-separated)
// Optional: INTERVAL, TIMEOUT, WARN_DAYS, CRITICAL_DAYS, PANIC_DAYS, SLACK_WEBHOOK_URL, DEDUP_HOURS
func LoadFromEnv() (AppConfig, error) {
	var cfg AppConfig

	raw := getenv("TLS_ENDPOINTS", "")
	if strings.TrimSpace(raw) == "" {
		return cfg, errors.New("TLS_ENDPOINTS is required (e.g. api.example.com:443,registry.local:5000)")
	}
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if !strings.Contains(p, ":") {
			p += ":443"
		}
		cfg.Endpoints = append(cfg.Endpoints, p)
	}

	interval, err := time.ParseDuration(getenv("INTERVAL", "10m"))
	if err != nil {
		return cfg, fmt.Errorf("invalid INTERVAL: %w", err)
	}
	timeout, err := time.ParseDuration(getenv("TIMEOUT", "5s"))
	if err != nil {
		return cfg, fmt.Errorf("invalid TIMEOUT: %w", err)
	}

	cfg.Interval = interval
	cfg.Timeout = timeout
	cfg.WarnDays = mustParseInt("WARN_DAYS", 14)
	cfg.CriticalDays = mustParseInt("CRITICAL_DAYS", 7)
	cfg.PanicDays = mustParseInt("PANIC_DAYS", 3)
	cfg.SlackWebhookURL = getenv("SLACK_WEBHOOK_URL", "")
	cfg.DedupeHours = mustParseInt("DEDUP_HOURS", 24)

	return cfg, nil
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func mustParseInt(k string, def int) int {
	v := getenv(k, "")
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		panic(fmt.Sprintf("invalid int for %s: %v", k, err))
	}
	return n
}
