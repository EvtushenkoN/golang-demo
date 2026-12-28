package config

// AI made package

import (
	"fmt"
	"regexp"
	"time"
)

// BotConfig is everything cmd/bot needs.
type BotConfig struct {
	Port            string
	WebhookSecret   string
	ShutdownTimeout time.Duration
	IndexPath       string
	Voyage          Voyage
	Claude          Claude
	Matrix          Matrix
	TelegramToken   string
	MaxConcurrent   int
}

// Telegram secret_token: 1-256 chars of A-Z a-z 0-9 _ -
var secretRegex = regexp.MustCompile(`^[A-Za-z0-9_-]{1,256}$`)

func LoadBot() (BotConfig, error) {
	e := &env{}

	cfg := BotConfig{
		Port:            fmt.Sprint(e.intRange("PORT", 8080, 1, 65535)),
		WebhookSecret:   e.required("TG_WEBHOOK_SECRET"),
		ShutdownTimeout: e.duration("SHUTDOWN_TIMEOUT", 10*time.Second),
		IndexPath:       e.str("INDEX_PATH", "data/index.json"),
		Voyage:          loadVoyage(e),
		Claude:          loadClaude(e),
		Matrix:          loadMatrix(e),
		TelegramToken:   e.required("TG_TOKEN"),
		MaxConcurrent:   e.intRange("MAX_CONCURRENT", 5, 1, 50),
	}

	// Empty is already reported by required; check the format only when set.
	if cfg.WebhookSecret != "" && !secretRegex.MatchString(cfg.WebhookSecret) {
		e.fail("TG_WEBHOOK_SECRET: must be 1-256 chars of A-Z a-z 0-9 _ -")
	}

	if err := e.err(); err != nil {
		return BotConfig{}, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}
