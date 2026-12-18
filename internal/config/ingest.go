package config

// AI made package

import "fmt"

// IngestConfig is everything cmd/ingest needs.
// Google credentials are not here: the Docs client finds them itself
// via Application Default Credentials (GOOGLE_APPLICATION_CREDENTIALS).
type IngestConfig struct {
	GDocID    string
	IndexPath string
	Voyage    Voyage
}

func LoadIngest() (IngestConfig, error) {
	e := &env{}

	cfg := IngestConfig{
		GDocID:    e.required("GDOC_ID"),
		IndexPath: e.str("INDEX_PATH", "data/index.json"),
		Voyage:    loadVoyage(e),
	}

	if err := e.err(); err != nil {
		return IngestConfig{}, fmt.Errorf("config: %w", err)
	}
	return cfg, nil
}
