package config

// AI made package

import (
	"strings"
	"time"
)

// Voyage holds embedding API settings, shared by the bot and ingest.
type Voyage struct {
	APIKey  string
	BaseURL string // https://ai.mongodb.com for Atlas keys, https://api.voyageai.com for Voyage keys
	Model   string
	Dims    int
	Timeout time.Duration
}

func loadVoyage(e *env) Voyage {
	return Voyage{
		APIKey:  e.required("VOYAGE_API_KEY"),
		BaseURL: strings.TrimRight(e.httpURL("VOYAGE_BASE_URL", "https://ai.mongodb.com"), "/"),
		Model:   e.str("VOYAGE_MODEL", "voyage-4"),
		Dims:    e.intRange("VOYAGE_DIMS", 1024, 256, 2048),
		Timeout: e.duration("VOYAGE_TIMEOUT", 30*time.Second),
	}
}
