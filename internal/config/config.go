package config

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"time"
)

type Config struct {
	Port            string
	TGSecret        string
	ShutdownTimeout time.Duration
}

// Telegram: 1–256 symbols, A-Z a-z 0-9 _ -
var secretRegex = regexp.MustCompile(`^[A-Za-z0-9_-]{1,256}$`)

func Load() (Config, error) {
	var errs []error
	cfg := Config{
		Port:     getenv("PORT", "8080"),
		TGSecret: os.Getenv("bot_webhook_secret"),
	}

	if p, err := strconv.Atoi(cfg.Port); err != nil || p < 1 || p > 65535 {
		errs = append(errs, fmt.Errorf("PORT: invalid value %q", cfg.Port))
	}

	if !secretRegex.MatchString(cfg.TGSecret) {
		errs = append(errs, errors.New("bot_webhook_secret: required, 1-256 chars of A-Z a-z 0-9 _ -"))
	}

	d, err := time.ParseDuration(getenv("SHUTDOWN_TIMEOUT", "10s"))
	if err != nil || d <= 0 {
		errs = append(errs, errors.New("SHUTDOWN_TIMEOUT: invalid duration"))
	}
	cfg.ShutdownTimeout = d

	if len(errs) > 0 {
		return Config{}, fmt.Errorf("config: %w", errors.Join(errs...))
	}
	return cfg, nil
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}